package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

func init() {
	register("pr-verify", "fail when the pull request body on stdin has no ## Verify section holding a verify run's summary.md or \"No observable change\" and why", runPRVerify)
}

func runPRVerify(_ context.Context, args []string) error {
	if len(args) != 0 {
		return errors.New("pr-verify takes no arguments. Pipe the pull request body to it")
	}
	body, err := io.ReadAll(os.Stdin)
	if err != nil {
		return fmt.Errorf("read the pull request body: %w", err)
	}
	return verifySection(string(body))
}

var (
	htmlComment     = regexp.MustCompile(`(?s)<!--.*?-->`)
	verifyHead      = regexp.MustCompile(`(?m)^## Verify[ \t]*$`)
	runSummary      = regexp.MustCompile(`(?m)^# Run \S+$`)
	noChangeWhy     = regexp.MustCompile(`(?i)^No observable change\W+\w`)
	errVerifyLacked = errors.New(`the pull request body's ## Verify section holds neither a verify run's summary.md nor "No observable change" with why. Paste the run's summary.md under ## Verify, or write "No observable change: <why>"`)
)

// verifySection checks the body's ## Verify section, which AGENTS.md's
// Verification rule asks every pull request to fill.
func verifySection(body string) error {
	body = htmlComment.ReplaceAllString(strings.ReplaceAll(body, "\r\n", "\n"), "")
	head := verifyHead.FindStringIndex(body)
	if head == nil {
		return errVerifyLacked
	}
	section, _, _ := strings.Cut(body[head[1]:], "\n## ")
	section = strings.TrimSpace(section)
	if runSummary.MatchString(section) || noChangeWhy.MatchString(section) {
		return nil
	}
	return errVerifyLacked
}
