// Package gitlog shells out to the local git binary to extract commit
// history and remote metadata, without requiring any third-party git library.
package gitlog

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"github.com/SalzBytes/gitloglore/internal/convcommit"
)

const (
	recordSep = "\x1e" // separates commits
	fieldSep  = "\x1f" // separates fields within a commit
)

// Commit combines git metadata with the parsed conventional-commit fields.
type Commit struct {
	Hash      string
	ShortHash string
	Author    string
	Date      string // YYYY-MM-DD
	convcommit.Commit
}

func run(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// List returns parsed commits for the given ref range (e.g. "v1.0.0..HEAD").
// An empty range lists the full history reachable from HEAD.
func List(dir string, revRange string) ([]Commit, error) {
	format := strings.Join([]string{"%H", "%an", "%ad", "%s", "%b"}, fieldSep) + recordSep
	args := []string{"log", "--date=short", "--pretty=format:" + format}
	if revRange != "" {
		args = append(args, revRange)
	}

	out, err := run(dir, args...)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(out) == "" {
		return nil, nil
	}

	records := strings.Split(out, recordSep)
	commits := make([]Commit, 0, len(records))

	for _, record := range records {
		record = strings.TrimPrefix(record, "\n")
		if strings.TrimSpace(record) == "" {
			continue
		}
		fields := strings.SplitN(record, fieldSep, 5)
		for len(fields) < 5 {
			fields = append(fields, "")
		}
		hash, author, date, subject, body := fields[0], fields[1], fields[2], fields[3], fields[4]

		parsed := convcommit.Parse(subject, body)
		short := hash
		if len(short) > 7 {
			short = short[:7]
		}
		commits = append(commits, Commit{
			Hash:      hash,
			ShortHash: short,
			Author:    author,
			Date:      date,
			Commit:    parsed,
		})
	}

	return commits, nil
}

// Tags returns repository tags sorted newest-created-first.
func Tags(dir string) ([]string, error) {
	out, err := run(dir, "tag", "--sort=-creatordate")
	if err != nil {
		return nil, err
	}
	var tags []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			tags = append(tags, line)
		}
	}
	return tags, nil
}

var (
	sshRemoteRe   = regexp.MustCompile(`^git@([^:]+):(.+?)(\.git)?$`)
	httpsRemoteRe = regexp.MustCompile(`^(https?://.+?)(\.git)?$`)
)

// RemoteWebURL returns a best-effort https web URL for the "origin" remote,
// normalizing SSH-style remotes (git@host:owner/repo.git) into web URLs.
// Returns "" if there's no remote or it can't be normalized.
func RemoteWebURL(dir string) string {
	out, err := run(dir, "config", "--get", "remote.origin.url")
	if err != nil {
		return ""
	}
	url := strings.TrimSpace(out)
	if url == "" {
		return ""
	}

	if m := sshRemoteRe.FindStringSubmatch(url); m != nil {
		return fmt.Sprintf("https://%s/%s", m[1], m[2])
	}
	if m := httpsRemoteRe.FindStringSubmatch(url); m != nil {
		return m[1]
	}
	return ""
}

// IsGitRepo reports whether dir is inside a git working tree.
func IsGitRepo(dir string) bool {
	out, err := run(dir, "rev-parse", "--is-inside-work-tree")
	return err == nil && strings.TrimSpace(out) == "true"
}

// CurrentBranch returns the name of the currently checked-out branch.
// Returns "HEAD" if in a detached-HEAD state.
func CurrentBranch(dir string) (string, error) {
	out, err := run(dir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// RefExists reports whether ref (a branch, tag, or commit-ish) resolves to
// a commit in this repository.
func RefExists(dir, ref string) bool {
	_, err := run(dir, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	return err == nil
}

// MergeBase returns the best common ancestor commit of two refs.
func MergeBase(dir, a, b string) (string, error) {
	out, err := run(dir, "merge-base", a, b)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}
