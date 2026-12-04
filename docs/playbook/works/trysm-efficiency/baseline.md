# Baseline of trysm-efficiency (U3)

Measured on 2026-11-28 on the owner's machine, branch `feat/playbook-v5-convergence`, commit `01d4d7b3`, with `tools/session-baseline` (U1, U2). Tokens and time only, no money (trysm-efficiency-2).

## How to repeat it

```sh
cd tools/session-baseline && go build -o /tmp/sb .   # from the repository root: cd tools/session-baseline
PROJ=~/.claude-instances/playbook/projects/-home-labdrian-labdrian-sdd-overlay
PLUGIN=~/.claude-instances/playbook/plugins/cache/playbook/playbook/5.5.6
INST=~/.claude-instances/playbook

/tmp/sb sessions "$PROJ"                      # tokens and wall time per session and subagent (add -json to aggregate)
CLAUDE_PROJECT_DIR=$PWD /tmp/sb hooks -n 10 -dir $PWD \
  -run 'session-start|adopt\.sh|ask\.sh|commit-check|memorycard-context' \
  -command version="labdrian version" -command status="labdrian status" \
  -command status-hooks="labdrian status-hooks" -command targets="labdrian targets" \
  -command doctor="labdrian doctor" \
  -file CLAUDE.md -file ~/.claude/CLAUDE.md -file $INST/CLAUDE.md -file ~/.claude-instances/shared/memorycard.md \
  $INST/settings.json $PLUGIN/hooks/hooks.json
for m in engine longterm-mem tools/deterministic-check-runner; do (cd $m && time go test -count=1 ./...); done
```

Do not pass `rules.md` or the wiki README as `-file`: `session-start.sh` already prints both, and the tool would count them twice. The hooks that write or notify (`moshi-hook`, `memorycard session ingest`, `memorycard-capture.sh`) are listed and not run.

## 1. Tokens and time per session

19 sessions with messages, 2026-11-25 to 2026-11-28 (25 transcripts; 6 are empty). Main sessions ran `claude-sonnet-5-5` (18) and `claude-opus-5-5` (1).

| | Messages | Output | Cache read | Cache creation |
|---|---|---|---|---|
| Main sessions | 1,668 | 904,678 | 304,522,326 | 3,527,615 |
| Subagents (25) | n/a | 353,906 | 48,458,658 | 1,986,403 |
| Total | | 1,258,584 | 352,980,984 | 5,514,018 |

- Subagents are 14% of cache-read tokens and 28% of output tokens. Main sessions carry the cost.
- Cache read per message is the context size of each call: 183,000 tokens on average, 373,000 in the longest session (`c5b7b4e8`, 315 messages, 1h36m, 117 M cache-read tokens). The smallest sessions run at 50,000 to 63,000.
- Subagents by type, cache-read tokens: general-purpose 32.4 M (7 runs, 43 min), fork 9.6 M (2), reviewer 3.6 M (4), auditor 1.7 M (6), Explore 0.96 M (2 runs, 2m44s), web-fetch 0.16 M (3), claude-code-guide 0.06 M (1). Models of subagents: sonnet-5-5 15, opus-5-5 6, haiku-5-5 4.
- Wall time includes idle time: one session shows 19h40m, another 5h19m with 4 messages. Wall time is not work time; messages and tokens are.

## 2. Hooks and verbs (median of 10 runs)

Hooks, with empty stdin:

| Hook | Median ms | Bytes to context |
|---|---|---|
| SessionStart `session-start.sh` (rules and wiki README) | 9.8 | 8,100 |
| SessionStart `memorycard-context.sh` | 28.1 | 2,026 |
| SessionStart `adopt.sh` | 6.5 | 0 |
| PreToolUse Bash `ask.sh` (11 entries, each runs only when its `if` matches a push, PR, merge or release) | 25 to 42 | 0 |
| PreToolUse Bash `commit-check.sh` (2 entries, on `git commit`) | 11 | 0 |

Measured outside the instance: `no-forbidden-shell.py` 18 ms (in `~/.claude/settings.json`, not in this instance). The slowest hook run is 47 ms. No hook is a latency problem.

Verbs of `labdrian`:

| Verb | Median ms | Bytes printed |
|---|---|---|
| `status` | 802 | **469,504** |
| `version` | **2,001** | 46 |
| `doctor` | 67 | 420 |
| `status-hooks` | 21 | 3,696 (exit 1) |
| `targets` | 18 | 12 |

- `labdrian status` prints about 470 KB (7,591 lines of diff stat): roughly 117,000 tokens if an agent ran it.
- `labdrian version` takes 2 s because it runs `git fetch origin '+refs/tags/v*:...'` (traced with `strace -f -e trace=execve`); it needs the network to print one line.
- `status-hooks` exits 1 here: the engine binary check fails (as its help says, it fails loudly without the binary). Not investigated.

## 3. What enters the context

| Source | Bytes |
|---|---|
| Plugin hook output (rules 5,967 + wiki README + framing) | 8,100 |
| `memorycard-context.sh` | 2,026 |
| `~/.claude/CLAUDE.md` | 4,493 |
| `shared/memorycard.md` | 3,931 |
| project `CLAUDE.md` | 406 |
| instance `CLAUDE.md` | 55 |
| **Session start total** | **19,011** (about 4,800 tokens) |

The session start is about 2.6% of the average context per call (183,000 tokens). It is cached after the first call.

## 4. Local checks (`go test -count=1 ./...`, wall time)

| Module | Seconds | Result |
|---|---|---|
| `longterm-mem` | 168 (package `cmd/longterm-mem` 127, `internal/query` 39) | FAIL |
| `engine` | 95 (package `cmd` about 100, `installer` 40) | FAIL |
| `tools/deterministic-check-runner` | 22 | ok |
| `tui` 1.6, `tools/session-baseline` 2.2, `tools/entry-contract-validator` 0.9, the rest under 1 | | `entry-contract-validator` FAIL |

Two packages (`engine/cmd`, `longterm-mem/cmd/longterm-mem`) are 230 of about 290 seconds. Four tests fail on a clean branch, before any change of this work:

- `engine/cmd` `TestCIJobRunsReviewAnchorOnPullRequestsAndMain`: `ci.yml` lacks the job `review-anchor`.
- `longterm-mem/cmd/longterm-mem` `TestGoldenPinsTheJSONErrorsOfTheToolchain` and `TestPromoteAddressMapGolden`: the goldens quote the error text of an older `encoding/json`; the installed Go says `jsontext.Value`.
- `tools/entry-contract-validator` `TestBundleAssetsAreTrackedAndVersionMatched`.

## Limits of this baseline

- One project (this repository), one machine, 19 sessions; no before and after of a cut exists yet.
- Hook timings run without the stdin Claude Code sends and without a real session; real latency is at least these.
- `ask.sh` timings are of an unfiltered call; in a session each runs only when its `if` matches.
- The tool does not measure test time or the cost of a model choice; section 4 was measured by hand with `time`.

## Cuts the baseline justifies

Candidate families are those of trysm-efficiency-4.

| Family | What the numbers say | Proposal |
|---|---|---|
| Output budget and recovery hints | `labdrian status` prints 470 KB and `version` waits 2 s on the network. One run of `status` costs about 24 times the whole session start (117,000 against 4,800 tokens). | Build it, narrowed to `status` (summary first, byte limit) and `version` (no fetch by default). |
| Tests selected by change | 290 s per full local check, 80% in two packages, and 4 failing tests that hide new failures. | Build it after the 4 failures are fixed or recorded as known. |
| Explore on haiku, model chosen at session start | Explore is 0.3% of cache-read tokens. The big subagent is general-purpose (9%) and the cost is in long main sessions (86%). | Do not build as defined. A cut on the length of main sessions (context at 183,000 tokens per call) is outside the four families; the owner may add it by a decision. |
| Guards with shrinking baseline, unknowns ledger | Nothing in this baseline measures it, and the sources do not show it. | Do not build. |
