// Command gitloglore generates an elegant CHANGELOG.md from a git
// repository's Conventional Commits history. It's a from-scratch Go
// reimplementation inspired by release-lab/whatchanged, structured so the
// same binary can later be driven from a VS Code extension via os/exec.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/SalzBytes/gitloglore/internal/changelog"
	"github.com/SalzBytes/gitloglore/internal/gitlog"
)

func main() {
	var (
		repoPath      = flag.String("repo", ".", "path to the git repository")
		revRange      = flag.String("range", "", `explicit commit range, e.g. "v1.0.0..HEAD" or "a1b2c3d..e4f5a6b" (full SHAs or short SHAs both work). Overrides -from/-to and -current-branch if set.`)
		fromRef       = flag.String("from", "", "starting point (older): tag, branch, or commit SHA. Combined with -to to build a range")
		toRef         = flag.String("to", "", `ending point (newer): tag, branch, or commit SHA (default "HEAD" when -from is set)`)
		currentBranch = flag.Bool("current-branch", false, `only include commits on the current branch that aren't yet in the base branch — handy for a pull-request changelog. Compares against the merge-base with -base (auto-detects "main"/"master" if -base is unset).`)
		baseBranch    = flag.String("base", "", `base branch to diff against when using -current-branch (default: auto-detect "origin/main", "main", "origin/master", or "master")`)
		output        = flag.String("output", "", `output file path (default: an auto-named "gitloglore-changelog-<datetime>.md" in the repo root). Use "-" to print to stdout instead of writing a file.`)
		title         = flag.String("title", "", "section title, e.g. a version number (default: \"Unreleased\", the range, or the current branch name)")
		prepend       = flag.Bool("prepend", false, "prepend to an existing output file instead of overwriting it")
		noAuthors     = flag.Bool("no-authors", false, "omit author names from entries")
		noLinks       = flag.Bool("no-links", false, "omit commit links even if a remote is detected")
		groupOrder    = flag.String("group-order", "", "comma-separated commit type order, e.g. \"feat,fix,docs\"")
		listTagsF     = flag.Bool("list-tags", false, "list tags in the repo (newest first) and exit")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "gitloglore — generate a changelog from Conventional Commits\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n  gitloglore [flags]\n\nFlags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  gitloglore\n")
		fmt.Fprintf(os.Stderr, "  gitloglore -range v1.0.0..HEAD -title v1.1.0 -prepend\n")
		fmt.Fprintf(os.Stderr, "  gitloglore -from a1b2c3d -to e4f5a6b -title \"hotfix batch\"\n")
		fmt.Fprintf(os.Stderr, "  gitloglore -from v1.0.0 -title v1.1.0   # -to defaults to HEAD\n")
		fmt.Fprintf(os.Stderr, "  gitloglore -current-branch               # changelog for a pull request\n")
		fmt.Fprintf(os.Stderr, "  gitloglore -current-branch -base develop -output -\n")
		fmt.Fprintf(os.Stderr, "  gitloglore -output - > CHANGELOG.md      # print to stdout instead\n")
		fmt.Fprintf(os.Stderr, "  gitloglore -repo ../other-project -list-tags\n")
	}
	flag.Parse()

	abs, err := filepath.Abs(*repoPath)
	if err != nil {
		fatal("resolve repo path: %v", err)
	}

	if !gitlog.IsGitRepo(abs) {
		fatal("%s is not inside a git working tree", abs)
	}

	if *listTagsF {
		tags, err := gitlog.Tags(abs)
		if err != nil {
			fatal("list tags: %v", err)
		}
		for _, t := range tags {
			fmt.Println(t)
		}
		return
	}

	// Build the effective range. -range wins if set; then -from/-to; then
	// -current-branch, which diffs against the merge-base of a base branch
	// (for pull-request-style changelogs of just this branch's commits).
	effectiveRange := *revRange
	defaultTitle := ""

	if effectiveRange == "" && (*fromRef != "" || *toRef != "") {
		if *fromRef == "" {
			fatal("-to requires -from (or use -range directly)")
		}
		to := *toRef
		if to == "" {
			to = "HEAD"
		}
		effectiveRange = *fromRef + ".." + to
	}

	if effectiveRange == "" && *currentBranch {
		branch, err := gitlog.CurrentBranch(abs)
		if err != nil {
			fatal("determine current branch: %v", err)
		}
		if branch == "HEAD" {
			fatal("-current-branch: repository is in a detached-HEAD state; check out your feature branch first")
		}

		base := *baseBranch
		if base == "" {
			candidates := []string{"origin/main", "main", "origin/master", "master"}
			for _, c := range candidates {
				if gitlog.RefExists(abs, c) {
					base = c
					break
				}
			}
			if base == "" {
				fatal("-current-branch: could not auto-detect a base branch (tried main/master); specify one with -base")
			}
		} else if !gitlog.RefExists(abs, base) {
			fatal("-current-branch: base ref %q does not exist", base)
		}

		if branch == base || strings.TrimPrefix(base, "origin/") == branch {
			fatal("-current-branch: you're on the base branch (%s); switch to your feature/PR branch first", branch)
		}

		mergeBase, err := gitlog.MergeBase(abs, base, "HEAD")
		if err != nil {
			fatal("compute merge-base with %s: %v", base, err)
		}

		effectiveRange = mergeBase + "..HEAD"
		defaultTitle = branch
	}

	commits, err := gitlog.List(abs, effectiveRange)
	if err != nil {
		fatal("read git log: %v", err)
	}
	if len(commits) == 0 {
		fmt.Fprintln(os.Stderr, "gitloglore: no commits found for the selected range")
		return
	}

	opts := changelog.Options{
		IncludeAuthors:     !*noAuthors,
		IncludeCommitLinks: !*noLinks,
		RemoteWebURL:       gitlog.RemoteWebURL(abs),
		Title:              *title,
	}
	if opts.Title == "" && defaultTitle != "" {
		opts.Title = defaultTitle
	} else if opts.Title == "" && effectiveRange != "" {
		opts.Title = effectiveRange
	}
	if *groupOrder != "" {
		var order []string
		for _, t := range strings.Split(*groupOrder, ",") {
			t = strings.TrimSpace(t)
			if t != "" {
				order = append(order, t)
			}
		}
		opts.GroupOrder = order
	}

	md := changelog.Generate(commits, opts)

	if *output == "-" {
		fmt.Print(md)
		return
	}

	outFile := *output
	if outFile == "" {
		outFile = fmt.Sprintf("gitloglore-changelog-%s.md", time.Now().Format("2006-01-02_15-04-05"))
	}

	outPath := outFile
	if !filepath.IsAbs(outPath) {
		outPath = filepath.Join(abs, outPath)
	}

	final := md
	if *prepend {
		if existing, err := os.ReadFile(outPath); err == nil {
			final = md + "\n" + strings.TrimLeft(string(existing), "\n")
		} else {
			final = "# Changelog\n\n" + md
		}
	} else if _, err := os.Stat(outPath); err != nil {
		final = "# Changelog\n\n" + md
	}

	if err := os.WriteFile(outPath, []byte(final), 0o644); err != nil {
		fatal("write output: %v", err)
	}
	fmt.Fprintf(os.Stderr, "gitloglore: wrote %d commit(s) to %s\n", len(commits), outPath)
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "gitloglore: "+format+"\n", args...)
	os.Exit(1)
}
