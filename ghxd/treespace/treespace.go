package treespace

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/xd-dash/smoke/ghxd/worktree"
)

const Schema = 1

type Entry struct {
	Name        string `json:"name"`
	Source      string `json:"source"`
	Repository  string `json:"repository"`
	PullRequest int    `json:"pull_request,omitempty"`
	Revision    string `json:"revision,omitempty"`
	Commit      string `json:"commit,omitempty"`
	HeadSHA     string `json:"head_sha,omitempty"`
	BaseSHA     string `json:"base_sha,omitempty"`
	ResolvedSHA string `json:"resolved_sha,omitempty"`
	Path        string `json:"path"`
	ObjectDB    string `json:"object_database,omitempty"`
}

type Manifest struct {
	Schema       int     `json:"schema"`
	Name         string  `json:"treespace"`
	Repositories []Entry `json:"repositories"`
}

type PRResolver struct {
	Client *http.Client
	Token  string
	APIBase string
}

type pullRequest struct {
	Head      struct{ SHA string `json:"sha"` } `json:"head"`
	Base      struct{ SHA string `json:"sha"` } `json:"base"`
	Mergeable *bool `json:"mergeable"`
}

type gitRef struct {
	Object struct {
		SHA string `json:"sha"`
	} `json:"object"`
}

var shaPattern = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)

func (r PRResolver) Resolve(ctx context.Context, repository string, number int, revision string) (Entry, error) {
	if !strings.Contains(repository, "/") || number < 1 || (revision != "head" && revision != "merge") {
		return Entry{}, fmt.Errorf("invalid pull request reference")
	}
	client := r.Client
	if client == nil {
		client = http.DefaultClient
	}
	pr := &pullRequest{}
	base := r.APIBase
	if base == "" { base = "https://api.github.com" }
	err := r.get(ctx, client, base+"/repos/"+repository+"/pulls/"+fmt.Sprint(number), pr)
	if err != nil {
		return Entry{}, err
	}
	if !shaPattern.MatchString(pr.Head.SHA) || !shaPattern.MatchString(pr.Base.SHA) {
		return Entry{}, fmt.Errorf("GitHub returned invalid pull request SHAs")
	}
	resolved := pr.Head.SHA
	if revision == "merge" {
		if pr.Mergeable != nil && !*pr.Mergeable {
			return Entry{}, fmt.Errorf("pull request is not mergeable")
		}
		ref := &gitRef{}
		err = r.get(ctx, client, base+"/repos/"+repository+"/git/ref/pull/"+fmt.Sprint(number)+"/merge", ref)
		if err != nil {
			return Entry{}, err
		}
		resolved = ref.Object.SHA
		if !shaPattern.MatchString(resolved) {
			return Entry{}, fmt.Errorf("GitHub returned invalid merge SHA")
		}
	}
	return Entry{Source: "github-pr", Repository: repository, PullRequest: number, Revision: revision, HeadSHA: pr.Head.SHA, BaseSHA: pr.Base.SHA, ResolvedSHA: resolved}, nil
}

func (r PRResolver) get(ctx context.Context, client *http.Client, endpoint string, value any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if r.Token != "" {
		req.Header.Set("Authorization", "Bearer "+r.Token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub lookup returned %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(value)
}

func Validate(m Manifest) error {
	if m.Schema != Schema || m.Name == "" || len(m.Repositories) == 0 {
		return fmt.Errorf("invalid treespace manifest")
	}
	names, paths := map[string]bool{}, map[string]bool{}
	for _, e := range m.Repositories {
		if e.Name == "" || names[e.Name] || e.Path == "" || filepath.IsAbs(e.Path) || paths[e.Path] {
			return fmt.Errorf("invalid treespace entry %q", e.Name)
		}
		if e.Source != "local" && e.Source != "github" && e.Source != "github-pr" {
			return fmt.Errorf("invalid source %q", e.Source)
		}
		if e.Source == "github-pr" {
			if e.PullRequest < 1 || (e.Revision != "head" && e.Revision != "merge") || !shaPattern.MatchString(e.HeadSHA) || !shaPattern.MatchString(e.BaseSHA) || !shaPattern.MatchString(e.ResolvedSHA) {
				return fmt.Errorf("invalid PR entry %q", e.Name)
			}
		} else if !shaPattern.MatchString(e.Commit) {
			return fmt.Errorf("entry %q requires an exact commit", e.Name)
		}
		names[e.Name], paths[e.Path] = true, true
	}
	return nil
}

func Resolve(ctx context.Context, m *Manifest, resolver PRResolver) error {
	if m == nil {
		return fmt.Errorf("manifest is required")
	}
	for i := range m.Repositories {
		e := &m.Repositories[i]
		if e.Source != "github-pr" {
			continue
		}
		resolved, err := resolver.Resolve(ctx, e.Repository, e.PullRequest, e.Revision)
		if err != nil {
			return fmt.Errorf("resolve %s PR %d: %w", e.Repository, e.PullRequest, err)
		}
		resolved.Name, resolved.Path = e.Name, e.Path
		*e = resolved
	}
	return Validate(*m)
}

func Materialize(ctx context.Context, root string, m Manifest, token string) (Manifest, error) {
	if err := Validate(m); err != nil {
		return Manifest{}, err
	}
	if err := os.MkdirAll(filepath.Join(root, ".objects"), 0700); err != nil {
		return Manifest{}, err
	}
	for i := range m.Repositories {
		e := &m.Repositories[i]
		sha := e.Commit
		if e.Source == "github-pr" {
			sha = e.ResolvedSHA
		}
		result, err := worktree.Seed(ctx, worktree.Options{
			Local: e.Source == "local", Repository: e.Repository, SHA: sha,
			Destination: filepath.Join(root, e.Path), Token: token,
			ObjectDatabaseRoot: filepath.Join(root, ".objects"),
		})
		if err != nil {
			return Manifest{}, fmt.Errorf("materialize %s: %w", e.Name, err)
		}
		e.ResolvedSHA, e.ObjectDB = result.SHA, result.ObjectDatabase
	}
	sort.Slice(m.Repositories, func(i, j int) bool { return m.Repositories[i].Name < m.Repositories[j].Name })
	body, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return Manifest{}, err
	}
	if err := os.WriteFile(filepath.Join(root, "treespace.json"), append(body, '\n'), 0600); err != nil {
		return Manifest{}, err
	}
	return m, nil
}
