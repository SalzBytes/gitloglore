package test

import (
	"testing"

	"github.com/SalzBytes/gitloglore/internal/convcommit"

)

func TestParseFeatWithScope(t *testing.T) {
	c := convcommit.Parse("feat(auth): add login flow", "")
	if c.Type != "feat" || c.Scope != "auth" || c.Subject != "add login flow" || c.Breaking {
		t.Fatalf("unexpected parse result: %+v", c)
	}
}

func TestParseBreakingBang(t *testing.T) {
	c := convcommit.Parse("feat(api)!: change response shape", "")
	if !c.Breaking {
		t.Fatalf("expected breaking=true, got %+v", c)
	}
}

func TestParseBreakingFooter(t *testing.T) {
	c := convcommit.Parse("fix: correct bug", "BREAKING CHANGE: removes old field")
	if !c.Breaking || c.BreakingDescription != "removes old field" {
		t.Fatalf("unexpected parse result: %+v", c)
	}
}

func TestParseNonConventional(t *testing.T) {
	c := convcommit.Parse("random commit without convention", "")
	if c.Type != "" || c.Subject != "random commit without convention" {
		t.Fatalf("unexpected parse result: %+v", c)
	}
}

func TestParseNoScope(t *testing.T) {
	c := convcommit.Parse("docs: update readme", "")
	if c.Type != "docs" || c.Scope != "" || c.Subject != "update readme" {
		t.Fatalf("unexpected parse result: %+v", c)
	}
}

func TestParseMultilineBody(t *testing.T) {
	c := convcommit.Parse("feat: do something", "line1\nline2\n\nBREAKING CHANGE: broke it")
	if !c.Breaking || c.BreakingDescription != "broke it" {
		t.Fatalf("unexpected parse result: %+v", c)
	}
}
