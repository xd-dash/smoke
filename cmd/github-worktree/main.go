package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	ghxdworktree "github.com/xd-dash/smoke/ghxd/worktree"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 || args[0] != "seed" {
		return usage()
	}
	fs := flag.NewFlagSet("github-worktree seed", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	local := fs.Bool("local", false, "use a local Git checkout instead of GitHub")
	repository := fs.String("repository", "", "GitHub owner/name or local checkout path")
	sha := fs.String("sha", "", "exact 40-character commit SHA")
	roleRef := fs.String("role-ref", "", "optional branch used only for provenance")
	destination := fs.String("destination", "", "destination for detached worktree")
	objectRoot := fs.String("object-root", "", "shared bare-object-database root")
	tokenEnv := fs.String("token-env", "GH_TOKEN", "environment variable containing GitHub token")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return usage()
	}
	token := ""
	if *tokenEnv != "" {
		token = os.Getenv(*tokenEnv)
	}
	result, err := ghxdworktree.Seed(ctx, ghxdworktree.Options{
		Local:              *local,
		Repository:         *repository,
		SHA:                *sha,
		RoleRef:            *roleRef,
		Destination:        *destination,
		Token:              token,
		ObjectDatabaseRoot: *objectRoot,
	})
	if err != nil {
		return err
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		return fmt.Errorf("encode worktree seed result: %w", err)
	}
	return nil
}

func usage() error {
	return fmt.Errorf("usage: github-worktree seed [--local] --repository <owner/name|path> --sha <40-char-sha> --destination <path> [--role-ref <branch>] [--object-root <path>] [--token-env <name>]")
}
