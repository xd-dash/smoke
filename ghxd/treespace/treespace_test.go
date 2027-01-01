package treespace

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestResolvePRHeadAndMerge(t *testing.T) {
	head := strings.Repeat("a", 40)
	base := strings.Repeat("b", 40)
	merge := strings.Repeat("c", 40)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/pulls/7"):
			_, _ = w.Write([]byte(`{"head":{"sha":"` + head + `"},"base":{"sha":"` + base + `"},"mergeable":true}`))
		case strings.HasSuffix(r.URL.Path, "/git/ref/pull/7/merge"):
			_, _ = w.Write([]byte(`{"object":{"sha":"` + merge + `"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := server.Client()
	resolver := PRResolver{Client: rewriteClient{Client: client, base: server.URL}}
	m := Manifest{Schema: Schema, Name: "pr-test", Repositories: []Entry{
		{Name: "head", Source: "github-pr", Repository: "xd-dash/smoke", PullRequest: 7, Revision: "head", Path: "head"},
		{Name: "merge", Source: "github-pr", Repository: "xd-dash/smoke", PullRequest: 7, Revision: "merge", Path: "merge"},
	}}
	if err := Resolve(context.Background(), &m, resolver); err != nil {
		t.Fatal(err)
	}
	if m.Repositories[0].ResolvedSHA != head || m.Repositories[1].ResolvedSHA != merge {
		t.Fatalf("resolved entries = %#v", m.Repositories)
	}
}

type rewriteClient struct {
	*http.Client
	base string
}

func (c rewriteClient) Do(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme = strings.Split(c.base, "://")[0]
	req.URL.Host = strings.TrimPrefix(c.base, req.URL.Scheme+"://")
	return c.Client.Do(req)
}

func TestValidateTreespaceManifest(t *testing.T) {
	sha := strings.Repeat("a", 40)
	m := Manifest{Schema: Schema, Name: "mixed", Repositories: []Entry{
		{Name: "local", Source: "local", Repository: "/tmp/repo", Commit: sha, Path: "local"},
		{Name: "github", Source: "github", Repository: "xd-dash/smoke", Commit: sha, Path: "github"},
	}}
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	m.Repositories[1].Path = "local"
	if err := Validate(m); err == nil {
		t.Fatal("expected duplicate path rejection")
	}
}
