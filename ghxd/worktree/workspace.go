package worktree

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const WorkspaceSchema = 1

type Repository struct {
	Name           string `json:"name"`
	Repository     string `json:"repository"`
	SHA            string `json:"commit"`
	RoleRef        string `json:"role_ref,omitempty"`
	Path           string `json:"path"`
	ObjectDatabase string `json:"object_database,omitempty"`
}

type Manifest struct {
	Schema       int          `json:"schema"`
	Workspace    string       `json:"workspace"`
	Repositories []Repository `json:"repositories"`
}

type SeedFunc func(Options) (Result, error)
type SeedRemoveFunc func(worktree, objectDatabase string) error

func ValidateManifest(m Manifest) error {
	if m.Schema != WorkspaceSchema { return fmt.Errorf("unsupported workspace schema %d", m.Schema) }
	if !validName(m.Workspace) { return fmt.Errorf("invalid workspace name") }
	if len(m.Repositories) == 0 { return fmt.Errorf("workspace requires at least one repository") }
	names, paths := map[string]bool{}, map[string]bool{}
	for _, r := range m.Repositories {
		if !validName(r.Name) || names[r.Name] { return fmt.Errorf("invalid or duplicate repository name %q", r.Name) }
		if !validRelativePath(r.Path) || paths[r.Path] { return fmt.Errorf("invalid or duplicate repository path %q", r.Path) }
		if !repositoryPattern.MatchString(r.Repository) || !shaPattern.MatchString(r.SHA) { return fmt.Errorf("invalid repository entry %q", r.Name) }
		names[r.Name], paths[r.Path] = true, true
	}
	return nil
}

func Create(root string, m Manifest, seed SeedFunc) (Manifest, error) {
	if err := ValidateManifest(m); err != nil { return Manifest{}, err }
	if seed == nil { return Manifest{}, fmt.Errorf("seed function is required") }
	root, err := filepath.Abs(root)
	if err != nil { return Manifest{}, err }
	if err := os.MkdirAll(root, 0o700); err != nil { return Manifest{}, err }
	for i := range m.Repositories {
		r := &m.Repositories[i]
		result, err := seed(Options{
			Repository: r.Repository, SHA: r.SHA, RoleRef: r.RoleRef,
			Destination: filepath.Join(root, r.Path),
			ObjectDatabaseRoot: filepath.Join(root, ".objects"),
		})
		if err != nil { return Manifest{}, fmt.Errorf("seed %s: %w", r.Name, err) }
		r.SHA, r.ObjectDatabase = result.SHA, result.ObjectDatabase
	}
	sort.Slice(m.Repositories, func(i, j int) bool { return m.Repositories[i].Name < m.Repositories[j].Name })
	if err := writeManifest(filepath.Join(root, "workspace.json"), m); err != nil { return Manifest{}, err }
	return m, nil
}

func Read(root string) (Manifest, error) {
	body, err := os.ReadFile(filepath.Join(root, "workspace.json"))
	if err != nil { return Manifest{}, err }
	var m Manifest
	if err := json.Unmarshal(body, &m); err != nil { return Manifest{}, fmt.Errorf("decode workspace manifest: %w", err) }
	if err := ValidateManifest(m); err != nil { return Manifest{}, err }
	return m, nil
}

func Destroy(root string, remove SeedRemoveFunc) error {
	m, err := Read(root)
	if err != nil { return err }
	if remove != nil {
		for _, r := range m.Repositories {
			if err := remove(filepath.Join(root, r.Path), r.ObjectDatabase); err != nil { return err }
		}
	}
	for _, r := range m.Repositories {
		if err := os.RemoveAll(filepath.Join(root, r.Path)); err != nil { return err }
	}
	// Keep .objects so repository object databases can be reused by later sandboxes.
	return os.Remove(filepath.Join(root, "workspace.json"))
}

func validName(v string) bool {
	return v != "" && v != "." && v != ".." && !strings.ContainsAny(v, `/\\`)
}

func validRelativePath(v string) bool {
	return v != "" && !filepath.IsAbs(v) && filepath.Clean(v) == v && v != "." &&
		!strings.HasPrefix(v, ".."+string(filepath.Separator)) && v != ".."
}

func writeManifest(path string, m Manifest) error {
	body, err := json.MarshalIndent(m, "", "  ")
	if err != nil { return err }
	body = append(body, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, body, 0o600); err != nil { return err }
	return os.Rename(tmp, path)
}
