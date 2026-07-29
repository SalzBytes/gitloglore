// Package convcommit parses commit subject/body text according to the
// Conventional Commits v1.0.0 specification: https://www.conventionalcommits.org/
package convcommit

import (
	"regexp"
	"strings"
)

// header matches: type(scope)!: subject
var headerRe = regexp.MustCompile(`^(\w+)(?:\(([^)]+)\))?(!)?:\s*(.+)$`)

// breakingFooterRe matches a "BREAKING CHANGE:" or "BREAKING-CHANGE:" footer line.
var breakingFooterRe = regexp.MustCompile(`(?im)^BREAKING[ -]CHANGE:\s*(.+)$`)

// Commit is a parsed conventional-commit message, independent of git metadata.
type Commit struct {
	Type                string // e.g. "feat", "fix"; empty if not conventional
	Scope               string // e.g. "auth"; empty if none
	Breaking            bool
	BreakingDescription string
	Subject             string
	Body                string
}

// Parse extracts type/scope/breaking/subject from a raw commit subject and body.
// If the subject does not match the conventional header format, Type and Scope
// are left empty and Subject holds the raw trimmed subject line.
func Parse(rawSubject, rawBody string) Commit {
	subject := strings.TrimSpace(rawSubject)
	body := strings.TrimSpace(rawBody)

	breakingMatch := breakingFooterRe.FindStringSubmatch(body)

	m := headerRe.FindStringSubmatch(subject)
	if m == nil {
		c := Commit{
			Subject:  subject,
			Body:     body,
			Breaking: breakingMatch != nil,
		}
		if breakingMatch != nil {
			c.BreakingDescription = strings.TrimSpace(breakingMatch[1])
		}
		return c
	}

	typ := strings.ToLower(m[1])
	scope := m[2]
	bang := m[3] == "!"
	subj := strings.TrimSpace(m[4])

	c := Commit{
		Type:     typ,
		Scope:    scope,
		Subject:  subj,
		Body:     body,
		Breaking: bang || breakingMatch != nil,
	}
	if breakingMatch != nil {
		c.BreakingDescription = strings.TrimSpace(breakingMatch[1])
	}
	return c
}
