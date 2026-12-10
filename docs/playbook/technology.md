# Technology

| Technology | Version | Why |
|---|---|---|
| Go, 14 separate modules (engine, tui, longterm-mem, identity, telemetry, archguard, 8 under `tools/`; audit-2026-12-01-1) | `go 1.21` in most; `1.26.1` in tui and longterm-mem; `1.26.0` in tools/lint | Open |
| Bubbletea, Bubbles, Lipgloss (TUI) | v1.3.10, v1.0.0, v1.1.0 | Open |
| `modernc.org/sqlite`, `modelcontextprotocol/go-sdk`, `pelletier/go-toml/v2` (longterm-mem) | v1.57.0, v1.7.0, v2.4.3 | Open |
| staticcheck (`honnef.co/go/tools`, from `tools/lint`), deadcode (`golang.org/x/tools/cmd/deadcode`), shellcheck (CI) | v0.7.0, v0.48.0, unpinned | Open |
| Claude Code with the plugin `playbook@playbook` (v5.x), read from the local directory `~/.local/share/playbook/plugins/playbook` (5.7.0 on 2026-12-02, while v5.8.3 is published) and updated when that directory is, never copied (audit-2026-12-01-3) | — | Open |
| Bash CLI: `bin/trysm` (`bin/labdrian-overlay` is a link to it, trysm-launch-3), `bin/overlay`, `bin/lib/*.sh` | — | Open |

The architecture's reasons are in the ADRs under `docs/architecture/` and in [hexagonal-target.md](../architecture/hexagonal-target.md).

## How a change is checked

Locally, `test-changed` (build it with `cd tools/test-changed && go build -o /tmp/test-changed .`, then run it from the repository root) runs `go test` on the modules and packages the working tree changes against `HEAD` reach, and `-all` runs the whole suite once per batch, before delivery (trysm-efficiency-8). A test that runs `go build` on a package it does not import is listed in `Builds` and runs when that package is reached; the backend tests of `tui` sit behind the `backend` tag, which `test-changed` does not pass, so it never runs them. A file outside every module runs the whole suite, except `docs/playbook/`, which runs `engine`.

CI, [.github/workflows/ci.yml](../../.github/workflows/ci.yml), on each pull request: `bash -n` on the CLI; `go test ./... -cover` on every Go module except `tools/lint`, which only builds the linters; gofmt and `go vet` on most modules; staticcheck on engine, tui, longterm-mem, archguard, identity and telemetry; deadcode on engine and tui; errcheck and nilerr are built but not run as a gate; `skills validate` against `skills.registry.yaml`; `gadu-generate --check` for drift of the agents generated from `roles/`; `plugin-generate --check` for drift of the plugin folder `plugins/trysm/`, then `claude plugin validate` on it and on the marketplace (job "Plugin Package", trysm-launch-33); `review anchor --merge HEAD`; the contract and fixture validators. Shellcheck runs but does not fail the build (`|| true`). [acceptance.yml](../../.github/workflows/acceptance.yml) runs the acceptance of the plugin on the published releases, after each release and on a pull request that changes it or the marketplace, whose entry it then takes from the branch; its cycle define → build → close is run by hand, and nothing is checked on macOS (trysm-launch-12, -41, -45).

A change to how the overlay behaves in a session is measured with the benchmark in `~/peer-benchmark`, outside this repository (peer-benchmark-9): hidden acceptance tests plus a blind review by another model count the defects (peer-benchmark-3), and its `README.md` and the [report](works/peer-benchmark/report.md) say how to run one cell or a batch.

## Delivery

Versioning: never by hand. `.github/workflows/release.yml` is the single writer: it computes semver from conventional commits on every push to `main` and tags `vX.Y.Z`, and it fails a run whose HEAD carries a hand-made tag, so `close` recommends no version and `release` is not used. The version of the repository exists only as the tag; `CHANGELOG.md` is not cut per release (audit-2026-11-25-3). After tagging, the same workflow runs `.github/scripts/publish-release.sh`: the engine's binaries for linux, amd64 and arm64 (trysm-launch-45), built with Go 1.26 and attached with their checksums to the GitHub release of the tag, and the plugin of that version in a commit on top of the tag, tagged `trysm--vX.Y.Z`, which the branch `stable` follows and where `version` is written (trysm-launch-37). A tag `release-test-<n>` pushed by hand publishes that commit as a prerelease and moves no branch.

Delivery default: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3).
