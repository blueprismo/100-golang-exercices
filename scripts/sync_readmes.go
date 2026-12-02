//go:build ignore

// sync_readmes keeps every exercise README.md synchronized with its starter
// and solution Go files and verifies that all GitBook SUMMARY.md links exist.
//
// Usage:
//
//	go run scripts/sync_readmes.go          # update READMEs in place
//	go run scripts/sync_readmes.go -check   # fail if any README is out of sync or any link is broken
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	starterStart  = "<!-- starter:start -->"
	starterEnd    = "<!-- starter:end -->"
	solutionStart = "<!-- solution:start -->"
	solutionEnd   = "<!-- solution:end -->"
)

var (
	exerciseDirRe = regexp.MustCompile(`^[0-9]{3}$`)
	fenceRe       = regexp.MustCompile("(?s)```[a-zA-Z0-9_-]*\\n.*?```")
	detailsRe     = regexp.MustCompile(`(?s)<details>.*?</details>`)
	mdLinkRe      = regexp.MustCompile(`\]\(([^)#]+)`)
)

func main() {
	checkOnly := flag.Bool("check", false, "check that READMEs are in sync and SUMMARY.md links are valid without modifying files")
	flag.Parse()

	var problems []string

	// 1. Validate SUMMARY.md links.
	problems = append(problems, checkMarkdownLinks("SUMMARY.md")...)

	// 2. Discover and sync all 100 exercise directories.
	entries, err := os.ReadDir(".")
	if err != nil {
		fatalf("read root dir: %v", err)
	}

	exerciseCount := 0
	updatedCount := 0

	for _, section := range entries {
		if !section.IsDir() || strings.HasPrefix(section.Name(), ".") {
			continue
		}
		subEntries, err := os.ReadDir(section.Name())
		if err != nil {
			continue
		}
		for _, sub := range subEntries {
			if !sub.IsDir() || !exerciseDirRe.MatchString(sub.Name()) {
				continue
			}
			exerciseCount++
			exDir := filepath.Join(section.Name(), sub.Name())
			changed, err := syncExercise(exDir, *checkOnly)
			if err != nil {
				problems = append(problems, fmt.Sprintf("%s: %v", exDir, err))
				continue
			}
			if changed {
				updatedCount++
				if *checkOnly {
					problems = append(problems, fmt.Sprintf("%s/README.md is out of sync with Go files (run `make sync-docs`)", exDir))
				}
			}
		}
	}

	if exerciseCount != 100 {
		problems = append(problems, fmt.Sprintf("expected 100 exercises, found %d", exerciseCount))
	}

	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintln(os.Stderr, "ERROR:", p)
		}
		os.Exit(1)
	}

	if *checkOnly {
		fmt.Printf("OK: all %d exercise READMEs are in sync and SUMMARY.md links are valid.\n", exerciseCount)
	} else {
		fmt.Printf("Synced %d/%d exercise READMEs; all SUMMARY.md links are valid.\n", updatedCount, exerciseCount)
	}
}

func syncExercise(dir string, checkOnly bool) (bool, error) {
	readmePath := filepath.Join(dir, "README.md")
	origBytes, err := os.ReadFile(readmePath)
	if err != nil {
		return false, fmt.Errorf("read README.md: %w", err)
	}

	starterFiles, err := collectGoFiles(dir)
	if err != nil {
		return false, err
	}
	solutionFiles, err := collectGoFiles(filepath.Join(dir, "solution"))
	if err != nil {
		return false, err
	}
	if len(starterFiles) == 0 || len(solutionFiles) == 0 {
		return false, fmt.Errorf("missing starter (%d) or solution (%d) .go files", len(starterFiles), len(solutionFiles))
	}

	starterBlock, err := renderGoBlocks(starterFiles, starterStart, starterEnd)
	if err != nil {
		return false, err
	}
	solutionBlock, err := renderGoBlocks(solutionFiles, solutionStart, solutionEnd)
	if err != nil {
		return false, err
	}

	updated, err := applySync(string(origBytes), starterBlock, solutionBlock)
	if err != nil {
		return false, err
	}

	if updated == string(origBytes) {
		return false, nil
	}
	if !checkOnly {
		if err := os.WriteFile(readmePath, []byte(updated), 0o644); err != nil {
			return false, fmt.Errorf("write README.md: %w", err)
		}
	}
	return true, nil
}

func collectGoFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read dir %s: %w", dir, err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	// Put non-test files before *_test.go files.
	slices.SortFunc(files, func(a, b string) int {
		aTest := strings.HasSuffix(a, "_test.go")
		bTest := strings.HasSuffix(b, "_test.go")
		if aTest != bTest {
			if aTest {
				return 1
			}
			return -1
		}
		return strings.Compare(a, b)
	})
	return files, nil
}

func renderGoBlocks(paths []string, startMarker, endMarker string) (string, error) {
	var buf bytes.Buffer
	buf.WriteString(startMarker)
	buf.WriteString("\n")
	for i, p := range paths {
		if i > 0 {
			buf.WriteString("\n")
		}
		if len(paths) > 1 {
			fmt.Fprintf(&buf, "**`%s`**\n\n", filepath.Base(p))
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return "", fmt.Errorf("read %s: %w", p, err)
		}
		buf.WriteString("```go\n")
		buf.WriteString(strings.TrimRight(string(src), "\n"))
		buf.WriteString("\n```\n")
	}
	buf.WriteString(endMarker)
	return buf.String(), nil
}

func applySync(content, starterBlock, solutionBlock string) (string, error) {
	// If markers already exist, replace cleanly between them.
	if strings.Contains(content, starterStart) && strings.Contains(content, solutionStart) {
		out, err := replaceBetween(content, starterStart, starterEnd, starterBlock)
		if err != nil {
			return "", err
		}
		out, err = replaceBetween(out, solutionStart, solutionEnd, solutionBlock)
		if err != nil {
			return "", err
		}
		return strings.TrimRight(out, "\n") + "\n", nil
	}

	// First-time migration: split on <details>...</details>.
	loc := detailsRe.FindStringIndex(content)
	if loc == nil {
		return "", fmt.Errorf("missing <details>...</details> section")
	}

	before := content[:loc[0]]
	after := content[loc[1]:]

	// Replace the last fenced code block before <details> with the starter block,
	// or append it if none exists before <details>.
	fences := fenceRe.FindAllStringIndex(before, -1)
	if len(fences) > 0 {
		last := fences[len(fences)-1]
		before = before[:last[0]] + starterBlock + before[last[1]:]
	} else {
		before = strings.TrimRight(before, "\n") + "\n\n" + starterBlock + "\n\n"
	}

	details := "<details>\n<summary>Solution:</summary>\n\n" + solutionBlock + "\n\n</details>"
	result := strings.TrimRight(before, "\n") + "\n\n" + details + strings.TrimRight(after, "\n") + "\n"
	return result, nil
}

func replaceBetween(s, start, end, replacement string) (string, error) {
	i := strings.Index(s, start)
	j := strings.Index(s, end)
	if i < 0 || j < 0 || j < i {
		return "", fmt.Errorf("malformed markers %s ... %s", start, end)
	}
	return s[:i] + replacement + s[j+len(end):], nil
}

func checkMarkdownLinks(mdPath string) []string {
	data, err := os.ReadFile(mdPath)
	if err != nil {
		return []string{fmt.Sprintf("read %s: %v", mdPath, err)}
	}
	baseDir := filepath.Dir(mdPath)
	var errs []string
	for _, m := range mdLinkRe.FindAllStringSubmatch(string(data), -1) {
		target := strings.TrimSpace(m[1])
		if target == "" || strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "mailto:") {
			continue
		}
		resolved := filepath.Join(baseDir, target)
		if _, err := os.Stat(resolved); err != nil {
			errs = append(errs, fmt.Sprintf("broken link in %s -> %s", mdPath, target))
		}
	}
	return errs
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
