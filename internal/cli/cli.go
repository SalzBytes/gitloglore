package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/SalzBytes/gitloglore/internal/changelog"
	"github.com/SalzBytes/gitloglore/internal/gitlog"

)

// Run parses arguments and runs the command. It returns an exit code.
func Run(stdout, stderr io.Writer, args []string) int {
	flags := flag.NewFlagSet("gitloglore", flag.ContinueOnError)
	flags.SetOutput(stderr)

	var (
		repoPath      = flags.String("repo", ".", "path to the git repository")
		revRange      = flags.String("range", "", `explicit commit range, e.g. "v1.0.0..HEAD" or "a1b2c3d..e4f5a6b" (full SHAs or short SHAs both work). Overrides -from/-to and -current-branch if set.`)
		fromRef       = flags.String("from", "", "starting point (older): tag, branch, or commit SHA. Combined with -to to build a range")
		toRef         = flags.String("to", "", `ending point (newer): tag, branch, or commit SHA (default "HEAD" when -from is set)`)
		currentBranch = flags.Bool("current-branch", false, `only include commits on the current branch that aren't yet in the base branch — handy for a pull-request changelog. Compares against the merge-base with -base (auto-detects "main"/"master" if -base is unset).`)
		baseBranch    = flags.String("base", "", `base branch to diff against when using -current-branch (default: auto-detect "origin/main", "main", "origin/master", or "master")`)
		output        = flags.String("output", "", `output file path (default: an auto-named "gitloglore-changelog-<datetime>.md" in the repo root). Use "-" to print to stdout instead of writing a file.`)
		title         = flags.String("title", "", "section title, e.g. a version number (default: \"Unreleased\", the range, or the current branch name)")
		prepend       = flags.Bool("prepend", false, "prepend to an existing output file instead of overwriting it")
		noAuthors     = flags.Bool("no-authors", false, "omit author names from entries")
		noLinks       = flags.Bool("no-links", false, "omit commit links even if a remote is detected")
		groupOrder    = flags.String("group-order", "", "comma-separated commit type order, e.g. \"feat,fix,docs\"")
		listTagsF     = flags.Bool("list-tags", false, "list tags in the repo (newest first) and exit")
	)

	flags.Usage = func() {
		fmt.Fprintf(stderr, "gitloglore — generate a changelog from Conventional Commits\n\n")
		fmt.Fprintf(stderr, "Usage:\n  gitloglore [flags]\n\nFlags:\n")
		flags.PrintDefaults()
		fmt.Fprintf(stderr, "\nExamples:\n")
		fmt.Fprintf(stderr, "  gitloglore\n")
		fmt.Fprintf(stderr, "  gitloglore -range v1.0.0..HEAD -title v1.1.0 -prepend\n")
		fmt.Fprintf(stderr, "  gitloglore -from a1b2c3d -to e4f5a6b -title \"hotfix batch\"\n")
		fmt.Fprintf(stderr, "  gitloglore -from v1.0.0 -title v1.1.0   # -to defaults to HEAD\n")
		fmt.Fprintf(stderr, "  gitloglore -current-branch               # changelog for a pull request\n")
		fmt.Fprintf(stderr, "  gitloglore -current-branch -base develop -output -\n")
		fmt.Fprintf(stderr, "  gitloglore -output - > CHANGELOG.md      # print to stdout instead\n")
		fmt.Fprintf(stderr, "  gitloglore -repo ../other-project -list-tags\n")
	}

	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 1
	}

	abs, err := filepath.Abs(*repoPath)
	if err != nil {
		fmt.Fprintf(stderr, "gitloglore: resolve repo path: %v\n", err)
		return 1
	}

	if !gitlog.IsGitRepo(abs) {
		fmt.Fprintf(stderr, "gitloglore: %s is not inside a git working tree\n", abs)
		return 1
	}

	if *listTagsF {
		tags, err := gitlog.Tags(abs)
		if err != nil {
			fmt.Fprintf(stderr, "gitloglore: list tags: %v\n", err)
			return 1
		}
		for _, t := range tags {
			fmt.Fprintln(stdout, t)
		}
		return 0
	}

	effectiveRange, defaultTitle, err := resolveRange(abs, *revRange, *fromRef, *toRef, *currentBranch, *baseBranch)
	if err != nil {
		fmt.Fprintf(stderr, "gitloglore: %v\n", err)
		return 1
	}

	commits, err := gitlog.List(abs, effectiveRange)
	if err != nil {
		fmt.Fprintf(stderr, "gitloglore: read git log: %v\n", err)
		return 1
	}
	if len(commits) == 0 {
		fmt.Fprintln(stderr, "gitloglore: no commits found for the selected range")
		return 0
	}

	opts := changelog.Options{
		IncludeAuthors:     !*noAuthors,
		IncludeCommitLinks: !*noLinks,
		RemoteWebURL:       gitlog.RemoteWebURL(abs),
		Title:              *title,
	}
	if opts.Title == "" {
		if defaultTitle != "" {
			opts.Title = defaultTitle
		} else if effectiveRange != "" {
			opts.Title = effectiveRange
		}
	}
	if *groupOrder != "" {
		opts.GroupOrder = parseGroupOrder(*groupOrder)
	}

	md := changelog.Generate(commits, opts)

	if *output == "-" {
		fmt.Fprint(stdout, md)
		return 0
	}

	outFile := *output
	if outFile == "" {
		outFile = fmt.Sprintf("gitloglore-changelog-%s.md", time.Now().Format("2006-01-02_15-04-05"))
	}

	outPath := outFile
	if !filepath.IsAbs(outPath) {
		outPath = filepath.Join(abs, outPath)
	}

	if err := writeChangelog(outPath, md, *prepend); err != nil {
		fmt.Fprintf(stderr, "gitloglore: write output: %v\n", err)
		return 1
	}

	fmt.Fprintf(stderr, "gitloglore: wrote %d commit(s) to %s\n", len(commits), outPath)
	return 0
}

func parseGroupOrder(s string) []string {
	var order []string
	for _, t := range strings.Split(s, ",") {
		t = strings.TrimSpace(t)
		if t != "" {
			order = append(order, t)
		}
	}
	return order
}

func resolveRange(abs, revRange, fromRef, toRef string, currentBranch bool, baseBranch string) (string, string, error) {
	if revRange != "" {
		return revRange, "", nil
	}

	if fromRef != "" || toRef != "" {
		if fromRef == "" {
			return "", "", fmt.Errorf("-to requires -from (or use -range directly)")
		}
		to := toRef
		if to == "" {
			to = "HEAD"
		}
		return fromRef + ".." + to, "", nil
	}

	if currentBranch {
		branch, err := gitlog.CurrentBranch(abs)
		if err != nil {
			return "", "", fmt.Errorf("determine current branch: %w", err)
		}
		if branch == "HEAD" {
			return "", "", fmt.Errorf("-current-branch: repository is in a detached-HEAD state; check out your feature branch first")
		}

		base := baseBranch
		if base == "" {
			candidates := []string{"origin/main", "main", "origin/master", "master"}
			for _, c := range candidates {
				if gitlog.RefExists(abs, c) {
					base = c
					break
				}
			}
			if base == "" {
				return "", "", fmt.Errorf("-current-branch: could not auto-detect a base branch (tried main/master); specify one with -base")
			}
		} else if !gitlog.RefExists(abs, base) {
			return "", "", fmt.Errorf("-current-branch: base ref %q does not exist", base)
		}

		if branch == base || strings.TrimPrefix(base, "origin/") == branch {
			return "", "", fmt.Errorf("-current-branch: you're on the base branch (%s); switch to your feature/PR branch first", branch)
		}

		mergeBase, err := gitlog.MergeBase(abs, base, "HEAD")
		if err != nil {
			return "", "", fmt.Errorf("compute merge-base with %s: %w", base, err)
		}

		return mergeBase + "..HEAD", branch, nil
	}

	return "", "", nil
}

func writeChangelog(path, md string, prepend bool) error {
	final := md
	if prepend {
		if existing, err := os.ReadFile(path); err == nil {
			final = md + "\n" + strings.TrimLeft(string(existing), "\n")
		} else {
			final = "# Changelog\n\n" + md
		}
	} else if _, err := os.Stat(path); err != nil {
		final = "# Changelog\n\n" + md
	}

	return os.WriteFile(path, []byte(final), 0o644)
}
