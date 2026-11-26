package main

// review launch (own-rdd T8c, S9; phase9-c25-review-hunt T4, S3 b): the one review verb that starts a reviewer. It reads
// the brief of the parent on stdin, binds the candidate as 'review bind' does, runs the reviewer of the runtime in the
// worktree of the binding (behind the Reviewer port of review/app) and records its reply as 'review record' records one.
// The reviewer is one
// tool-free `claude --print` (review/claudeprint) over its lean preamble (the JSON Schema of the reply, no deployed
// agent file), the brief and the frozen context of the candidate. Every refusal
// that comes before the reviewer starts is exit 1; a reply that 'review record' would refuse is exit 2, and what it prints
// when it is stored is what 'review record' prints.

import (
	"errors"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/review/claudeprint"
)

// launchRuntimeClaude is the one runtime 'review launch' starts a reviewer on.
const launchRuntimeClaude = "claude"

// errLaunchRuntime is what a --runtime other than claude is refused with.
var errLaunchRuntime = errors.New("--runtime must be claude")

// runReviewLaunch implements 'review launch --runtime claude --feature --base --head --rows --model [--cwd]'.
func runReviewLaunch(p process, d deps, args []string) {
	fail := func(err error) { reviewFailed(p, "launch", err) }
	f, err := parseReviewFlags(args, "--runtime", "--feature", "--base", "--head", "--rows", "--model", "--cwd")
	if err == nil && f.has("--runtime") && f.runtime != launchRuntimeClaude {
		err = errLaunchRuntime
	}
	if err == nil {
		err = f.require("--runtime", "--feature", "--base", "--head", "--rows", "--model")
	}
	if err != nil {
		fail(err)
		return
	}
	dir, err := reviewPath(d, f.cwd)
	if err != nil {
		fail(err)
		return
	}
	brief, err := readReviewReply(p, d, "")
	if err != nil {
		fail(err)
		return
	}
	service := newReviewService(d)
	reviewer := claudeprint.New(d.launchClaudeRunner(), claudeprint.Options{Environ: d.environment()})
	service = service.WithFrozenContext()
	recorded, err := service.WithReviewer(reviewer).Launch(dir, f.feature, f.base, f.head, f.rows, f.model, brief)
	if err != nil {
		fail(err)
		return
	}
	reportRecorded(p, recorded)
}
