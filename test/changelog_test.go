package test

import (
	"strings"
	"testing"

	"github.com/SalzBytes/gitloglore/internal/changelog"
	"github.com/SalzBytes/gitloglore/internal/convcommit"
	"github.com/SalzBytes/gitloglore/internal/gitlog"

)

func TestGenerateChangelog(t *testing.T) {
	commits := []gitlog.Commit{
		{
			Hash:      "abcdef1234567890",
			ShortHash: "abcdef1",
			Author:    "John Doe",
			Date:      "2026-07-29",
			Commit: convcommit.Commit{
				Type:    "feat",
				Scope:   "core",
				Subject: "add super feature",
			},
		},
		{
			Hash:      "1234567abcdefghi",
			ShortHash: "1234567",
			Author:    "Jane Doe",
			Date:      "2026-07-29",
			Commit: convcommit.Commit{
				Type:     "fix",
				Scope:    "",
				Subject:  "resolve memory leak",
				Breaking: true,
			},
		},
	}

	opts := changelog.Options{
		IncludeAuthors:     true,
		IncludeCommitLinks: true,
		RemoteWebURL:       "https://github.com/example/repo",
		Title:              "v1.0.0",
	}

	md := changelog.Generate(commits, opts)

	if !strings.Contains(md, "## v1.0.0 (") {
		t.Fatalf("expected version header, got:\n%s", md)
	}

	if !strings.Contains(md, "### BREAKING CHANGES") {
		t.Fatalf("expected BREAKING CHANGES section, got:\n%s", md)
	}

	if !strings.Contains(md, "### Features") {
		t.Fatalf("expected Features section, got:\n%s", md)
	}

	if !strings.Contains(md, "- **core:** add super feature ([`abcdef1`](https://github.com/example/repo/commit/abcdef1234567890)) — _John Doe_") {
		t.Fatalf("expected feature entry, got:\n%s", md)
	}
}
