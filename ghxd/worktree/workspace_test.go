package worktree

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkspaceCreatesMultiRepositoryManifest(t *testing.T) {
	root := filepath.Join(t.TempDir(), "sandbox")
	seeded := map[string]Options{}
	seed := func(o Options) (Result, error) {
		seeded[o.Repository] = o
		if err := os.MkdirAll(o.Destination, 0o700); err != nil { return Result{}, err }
		return Result{Repository: o.Repository, SHA: o.SHA, Worktree: o.Destination,
			ObjectDatabase: filepath.Join(o.ObjectDatabaseRoot, o.Repository+".git"), Detached: true, Clean: true}, nil
	}
	m, err := Create(root, Manifest{Schema: WorkspaceSchema, Workspace: "game-test", Repositories: []Repository{
		{Name: "game", Repository: "owner/game", SHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", RoleRef: "main", Path: "game"},
		{Name: "roblo", Repository: "xd-dash/roblo.xd", SHA: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", RoleRef: "cal/0.20261231.0", Path: "roblo"},
	}}, seed)
	if err != nil { t.Fatal(err) }
	if len(seeded) != 2 || seeded["owner/game"].Destination != filepath.Join(root, "game") ||
		seeded["xd-dash/roblo.xd"].Destination != filepath.Join(root, "roblo") { t.Fatalf("unexpected seeds: %#v", seeded) }
	got, err := Read(root)
	if err != nil { t.Fatal(err) }
	if got.Repositories[0].Name != "game" || got.Repositories[1].Name != "roblo" { t.Fatalf("repositories not deterministic: %#v", got.Repositories) }
}

func TestWorkspaceRejectsDuplicatePaths(t *testing.T) {
	err := ValidateManifest(Manifest{Schema: WorkspaceSchema, Workspace: "x", Repositories: []Repository{
		{Name: "one", Repository: "owner/one", SHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Path: "src"},
		{Name: "two", Repository: "owner/two", SHA: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", Path: "src"},
	}})
	if err == nil { t.Fatal("expected duplicate path rejection") }
}

func TestWorkspaceDestroyRemovesTreesButRetainsObjects(t *testing.T) {
	root := filepath.Join(t.TempDir(), "sandbox")
	seed := func(o Options) (Result, error) {
		if err := os.MkdirAll(o.ObjectDatabaseRoot, 0o700); err != nil { return Result{}, err }
		return Result{Repository: o.Repository, SHA: o.SHA, ObjectDatabase: filepath.Join(o.ObjectDatabaseRoot, "repo.git")}, nil
	}
	if _, err := Create(root, Manifest{Schema: WorkspaceSchema, Workspace: "x", Repositories: []Repository{
		{Name: "repo", Repository: "owner/repo", SHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Path: "repo"},
	}}, seed); err != nil { t.Fatal(err) }
	called := false
	if err := Destroy(root, func(worktree, object string) error { called = true; return nil }); err != nil { t.Fatal(err) }
	if !called { t.Fatal("expected repository cleanup") }
	if _, err := os.Stat(filepath.Join(root, "workspace.json")); !os.IsNotExist(err) { t.Fatalf("manifest still exists: %v", err) }
	if _, err := os.Stat(filepath.Join(root, ".objects")); err != nil { t.Fatalf("object database root was not retained: %v", err) }
}
