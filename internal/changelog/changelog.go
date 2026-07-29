// Package changelog renders a slice of gitlog.Commit into grouped markdown,
// similar in spirit to release-lab/whatchanged's template output.
package changelog

import (
	"fmt"
	"strings"
	"time"

	"github.com/SalzBytes/gitloglore/internal/gitlog"

)

// Options controls how the markdown is rendered.
type Options struct {
	GroupOrder         []string // commit types, in the order sections should appear
	IncludeAuthors     bool
	IncludeCommitLinks bool
	RemoteWebURL       string // "" disables links even if IncludeCommitLinks is true
	Title              string // section heading, e.g. "v1.2.0" or "Unreleased"
}

var typeLabels = map[string]string{
	"feat":     "Features",
	"fix":      "Bug Fixes",
	"perf":     "Performance Improvements",
	"refactor": "Code Refactoring",
	"docs":     "Documentation",
	"build":    "Build System",
	"ci":       "Continuous Integration",
	"test":     "Tests",
	"chore":    "Chores",
	"style":    "Styles",
	"revert":   "Reverts",
}

func defaultGroupOrder() []string {
	return []string{"feat", "fix", "perf", "refactor", "docs", "build", "ci", "test", "chore", "style", "revert"}
}

func commitLink(c gitlog.Commit, o Options) string {
	if o.IncludeCommitLinks && o.RemoteWebURL != "" {
		return fmt.Sprintf("[`%s`](%s/commit/%s)", c.ShortHash, o.RemoteWebURL, c.Hash)
	}
	return "`" + c.ShortHash + "`"
}

func formatEntry(c gitlog.Commit, o Options) string {
	var b strings.Builder
	b.WriteString("- ")
	if c.Scope != "" {
		fmt.Fprintf(&b, "**%s:** ", c.Scope)
	}
	b.WriteString(c.Subject)
	fmt.Fprintf(&b, " (%s)", commitLink(c, o))
	if o.IncludeAuthors {
		fmt.Fprintf(&b, " — _%s_", c.Author)
	}
	return b.String()
}

func label(typ string) string {
	if l, ok := typeLabels[typ]; ok {
		return l
	}
	if typ == "" {
		return "Other Changes"
	}
	return strings.ToUpper(typ[:1]) + typ[1:]
}

// Generate renders grouped markdown for the given commits.
func Generate(commits []gitlog.Commit, o Options) string {
	if len(o.GroupOrder) == 0 {
		o.GroupOrder = defaultGroupOrder()
	}
	title := o.Title
	if title == "" {
		title = "Unreleased"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "## %s (%s)\n\n", title, time.Now().Format("2006-01-02"))

	writeBreaking(&b, commits, o)

	byType, other, typeOrder := groupCommits(commits)

	// Emit configured types first, in configured order, then any leftover
	// types not present in GroupOrder, in first-seen order.
	emitted := map[string]bool{}
	for _, typ := range o.GroupOrder {
		if group, ok := byType[typ]; ok {
			writeSection(&b, label(typ), group, o)
			emitted[typ] = true
		}
	}
	for _, typ := range typeOrder {
		if emitted[typ] {
			continue
		}
		writeSection(&b, label(typ), byType[typ], o)
	}

	if len(other) > 0 {
		writeSection(&b, "Other Changes", other, o)
	}

	return strings.TrimRight(b.String(), "\n") + "\n"
}

func writeBreaking(b *strings.Builder, commits []gitlog.Commit, o Options) {
	var breaking []gitlog.Commit
	for _, c := range commits {
		if c.Breaking {
			breaking = append(breaking, c)
		}
	}
	if len(breaking) == 0 {
		return
	}

	b.WriteString("### BREAKING CHANGES\n\n")
	for _, c := range breaking {
		desc := c.BreakingDescription
		if desc == "" {
			desc = c.Subject
		}
		fmt.Fprintf(b, "- %s (%s)\n", desc, commitLink(c, o))
	}
	b.WriteString("\n")
}

func groupCommits(commits []gitlog.Commit) (map[string][]gitlog.Commit, []gitlog.Commit, []string) {
	byType := map[string][]gitlog.Commit{}
	var other []gitlog.Commit
	var typeOrder []string
	seen := map[string]bool{}

	for _, c := range commits {
		if c.Type == "" {
			other = append(other, c)
			continue
		}
		if !seen[c.Type] {
			seen[c.Type] = true
			typeOrder = append(typeOrder, c.Type)
		}
		byType[c.Type] = append(byType[c.Type], c)
	}

	return byType, other, typeOrder
}

func writeSection(b *strings.Builder, title string, group []gitlog.Commit, o Options) {
	fmt.Fprintf(b, "### %s\n\n", title)
	for _, c := range group {
		b.WriteString(formatEntry(c, o))
		b.WriteString("\n")
	}
	b.WriteString("\n")
}
