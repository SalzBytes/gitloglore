package convcommit

import "testing"

func TestParseFeatWithScope(t *testing.T) {
	c := Parse("feat(auth): add login flow", "")
	if c.Type != "feat" || c.Scope != "auth" || c.Subject != "add login flow" || c.Breaking {
		t.Fatalf("unexpected parse result: %+v", c)
	}
}

func TestParseBreakingBang(t *testing.T) {
	c := Parse("feat(api)!: change response shape", "")
	if !c.Breaking {
		t.Fatalf("expected breaking=true, got %+v", c)
	}
}

func TestParseBreakingFooter(t *testing.T) {
	c := Parse("fix: correct bug", "BREAKING CHANGE: removes old field")
	if !c.Breaking || c.BreakingDescription != "removes old field" {
		t.Fatalf("unexpected parse result: %+v", c)
	}
}

func TestParseNonConventional(t *testing.T) {
	c := Parse("random commit without convention", "")
	if c.Type != "" || c.Subject != "random commit without convention" {
		t.Fatalf("unexpected parse result: %+v", c)
	}
}

func TestParseNoScope(t *testing.T) {
	c := Parse("docs: update readme", "")
	if c.Type != "docs" || c.Scope != "" || c.Subject != "update readme" {
		t.Fatalf("unexpected parse result: %+v", c)
	}
}
