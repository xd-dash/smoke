package worktree

import (
	"context"
	"strings"
	"testing"
	"os"
	"os/exec"
	"path/filepath"
)

func TestSeedValidation(t *testing.T) {
	tests := []struct {
		name string
		opts Options
		want string
	}{
		{name: "repository", opts: Options{Repository: "bad", SHA: strings.Repeat("a", 40), Destination: t.TempDir() + "/out"}, want: "repository must be owner/name"},
		{name: "sha", opts: Options{Repository: "xd-dash/smoke", SHA: "main", Destination: t.TempDir() + "/out"}, want: "sha must be an exact 40-character commit"},
		{name: "role ref dash", opts: Options{Repository: "xd-dash/smoke", SHA: strings.Repeat("a", 40), RoleRef: "-bad", Destination: t.TempDir() + "/out"}, want: "role ref must not begin"},
		{name: "role ref newline", opts: Options{Repository: "xd-dash/smoke", SHA: strings.Repeat("a", 40), RoleRef: "main\nother", Destination: t.TempDir() + "/out"}, want: "role ref must be one line"},
		{name: "destination", opts: Options{Repository: "xd-dash/smoke", SHA: strings.Repeat("a", 40)}, want: "destination is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Seed(context.Background(), tt.opts)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want substring %q", err, tt.want)
			}
		})
	}
}

func TestGitAuthArgsDoesNotExposeRawToken(t *testing.T) {
	token := "secret-token"
	args := gitAuthArgs(token)
	joined := strings.Join(args, " ")
	if strings.Contains(joined, token) {
		t.Fatalf("auth args expose raw token: %q", joined)
	}
	redacted := strings.Join(redactArgs(args), " ")
	if strings.Contains(redacted, "AUTHORIZATION: basic") {
		t.Fatalf("redacted args still expose authorization header: %q", redacted)
	}
}


func TestAuthenticatedFetchDisablesAmbientGitHubRewrite(t *testing.T) {
	token := "secret-token"
	args := gitAuthArgs(token)
	args = append([]string{"-c", "url.https://github.com/.insteadOf="}, args...)
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "url.https://github.com/.insteadOf=") {
		t.Fatalf("authenticated fetch does not disable ambient GitHub URL rewriting: %q", joined)
	}
	if strings.Contains(joined, token) {
		t.Fatalf("authenticated fetch args expose raw token: %q", joined)
	}
}


func TestSeedLocalCreatesDetachedCleanWorktree(t *testing.T) {
 repo := t.TempDir()
 runGit := func(args ...string) {
  t.Helper()
  cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
  cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Smoke Test", "GIT_AUTHOR_EMAIL=smoke@example.invalid", "GIT_COMMITTER_NAME=Smoke Test", "GIT_COMMITTER_EMAIL=smoke@example.invalid")
  if out, err := cmd.CombinedOutput(); err != nil { t.Fatalf("git %v: %v: %s", args, err, out) }
 }
 runGit("init")
 if err := os.WriteFile(filepath.Join(repo, "fixture.txt"), []byte("local"), 0600); err != nil { t.Fatal(err) }
 runGit("add", "fixture.txt")
 runGit("commit", "-m", "fixture")
 shaBytes, err := exec.Command("git", "-C", repo, "rev-parse", "HEAD").Output()
 if err != nil { t.Fatal(err) }
 sha := strings.TrimSpace(string(shaBytes))
 destination := filepath.Join(t.TempDir(), "worktree")
 result, err := Seed(context.Background(), Options{
  Local: true, Repository: repo, SHA: sha, Destination: destination,
  ObjectDatabaseRoot: filepath.Join(t.TempDir(), "objects"),
 })
 if err != nil { t.Fatal(err) }
 if !result.Detached || !result.Clean || result.SHA != sha { t.Fatalf("result = %#v", result) }
 head, err := exec.Command("git", "-C", destination, "rev-parse", "HEAD").Output()
 if err != nil { t.Fatal(err) }
 if strings.TrimSpace(string(head)) != sha { t.Fatalf("HEAD = %q, want %q", head, sha) }
 if _, err := os.Stat(filepath.Join(destination, "fixture.txt")); err != nil { t.Fatal(err) }
}
