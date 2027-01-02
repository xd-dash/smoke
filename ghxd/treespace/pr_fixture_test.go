package treespace

import (
	"strings"
	"testing"
)

func TestPRFixtureUsesPinnedRevisionMetadata(t *testing.T) {
	sha := strings.Repeat("a", 40)
	m := Manifest{
		Schema: Schema,
		Name: "pr-fixture",
		Repositories: []Entry{{
			Name: "fixture",
			Source: "github-pr",
			Repository: "xd-dash/smoke",
			PullRequest: 1,
			Revision: "head",
			HeadSHA: sha,
			BaseSHA: sha,
			ResolvedSHA: sha,
			Path: "fixture",
		}},
	}
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
}
