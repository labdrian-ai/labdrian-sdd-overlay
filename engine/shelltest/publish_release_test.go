package shelltest

// .github/scripts/publish-release.sh, which release.yml runs for a tag that is on origin: it puts the
// engine's binaries on the GitHub release and publishes the plugin of that version in a commit of its own
// (trysm-launch-37). It runs here against an origin that is a directory, with a gh that records what it is
// asked and a go that fakes the builds and runs the real engine for the rest.

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen"
)

type publication struct {
	t                *testing.T
	origin, work, gh string
	env              []string
	manifest, market string
}

func newPublication(t *testing.T) *publication {
	t.Helper()
	overlaytest.RequireBash(t)
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go on PATH")
	}
	dir := t.TempDir()
	p := &publication{t: t, origin: filepath.Join(dir, "origin.git"), work: filepath.Join(dir, "work"), gh: filepath.Join(dir, "gh"),
		manifest: plugingen.Dir + "/.claude-plugin/plugin.json", market: ".claude-plugin/marketplace.json"}

	bin := filepath.Join(dir, "bin")
	// release view says whether release create was run; upload keeps the files, unless a test says to fail.
	overlaytest.WriteTool(t, filepath.Join(bin, "gh"), `#!/bin/sh
set -eu
echo "$*" >> "$GH_DIR/calls"
case "$1 $2" in
"release view") [ -f "$GH_DIR/$3.created" ] ;;
"release create") : > "$GH_DIR/$3.created" ;;
"release upload")
	[ ! -f "$GH_DIR/fail-upload" ] || exit 1
	tag=$3; shift 3
	mkdir -p "$GH_DIR/$tag"
	for f; do [ "$f" = --clobber ] || cp "$f" "$GH_DIR/$tag/"; done ;;
*) exit 1 ;;
esac
`)
	overlaytest.WriteTool(t, filepath.Join(bin, "go"), `#!/bin/sh
set -eu
if [ "$1" = build ]; then
	while [ "$1" != -o ]; do shift; done
	echo "engine $GOOS-$GOARCH cgo=$CGO_ENABLED" > "$2"
	exit 0
fi
shift
exec "`+realGo+`" -C "`+filepath.Join(overlaytest.RepoRoot(t), "engine")+`" run "$@"
`)
	if err := os.MkdirAll(p.gh, 0o755); err != nil {
		t.Fatal(err)
	}
	p.env = overlaytest.Env(t.TempDir(), "", overlaytest.ToolchainEnv(t)...)
	p.env = append(p.env, "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "GH_DIR="+p.gh, "GITHUB_REPOSITORY=owner/repo")

	overlaytest.Git(t, dir, p.env, "init", "--quiet", "--bare", "--initial-branch=main", p.origin)
	overlaytest.Git(t, dir, p.env, "clone", "--quiet", p.origin, p.work)
	p.write(p.manifest, `{"name":"trysm"}`)
	p.write(p.market, `{"plugins":[{"name":"trysm","source":{"source":"git-subdir","ref":"stable"}}]}`)
	p.write("engine/go.mod", "module placeholder\n")
	p.git("add", "-A")
	p.git("commit", "--quiet", "-m", "first")
	p.git("push", "--quiet", "origin", "HEAD:main")
	return p
}

func (p *publication) write(path, content string) {
	p.t.Helper()
	full := filepath.Join(p.work, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		p.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		p.t.Fatal(err)
	}
}

func (p *publication) git(args ...string) string {
	p.t.Helper()
	return strings.TrimSpace(overlaytest.Git(p.t, p.work, p.env, args...))
}

// ref is the commit origin has at name, "" when it has no such ref.
func (p *publication) ref(name string) string {
	p.t.Helper()
	out := strings.TrimSpace(overlaytest.Git(p.t, p.origin, p.env, "for-each-ref", "--format=%(objectname)", name))
	if out == "" {
		return ""
	}
	return strings.TrimSpace(overlaytest.Git(p.t, p.origin, p.env, "rev-parse", name+"^{commit}"))
}

// tag puts a new commit on main, tags it as the release workflow does and checks it out.
func (p *publication) tag(name string) (commit string) {
	p.t.Helper()
	p.git("checkout", "--quiet", "main")
	p.write("notes", name+"\n")
	p.git("add", "-A")
	p.git("commit", "--quiet", "-m", name)
	p.git("tag", "-a", name, "-m", name)
	p.git("push", "--quiet", "origin", "main", name)
	return p.git("rev-parse", "HEAD")
}

func (p *publication) publish(tag string) (string, error) {
	p.t.Helper()
	p.git("checkout", "--quiet", "--force", tag)
	script := filepath.Join(overlaytest.RepoRoot(p.t), ".github", "scripts", "publish-release.sh")
	return overlaytest.Combined(p.t, script, p.env, p.work, tag)
}

func (p *publication) mustPublish(tag string) {
	p.t.Helper()
	if out, err := p.publish(tag); err != nil {
		p.t.Fatalf("publish %s: %v\n%s", tag, err, out)
	}
}

func (p *publication) at(ref, path string) string {
	p.t.Helper()
	return overlaytest.Git(p.t, p.origin, p.env, "show", ref+":"+path)
}

func (p *publication) calls() string {
	p.t.Helper()
	data, err := os.ReadFile(filepath.Join(p.gh, "calls"))
	if err != nil && !os.IsNotExist(err) {
		p.t.Fatal(err)
	}
	return string(data)
}

func TestPublishReleasePutsTheBinariesOnTheReleaseAndThePluginOnStable(t *testing.T) {
	p := newPublication(t)
	released := p.tag("v4.0.0")
	main := p.ref("refs/heads/main")

	p.mustPublish("v4.0.0")

	plugin := p.ref("refs/tags/trysm--v4.0.0")
	if plugin == "" || p.ref("refs/heads/stable") != plugin {
		t.Fatalf("tag at %q, stable at %q: want both on the same commit", plugin, p.ref("refs/heads/stable"))
	}
	if parent := strings.TrimSpace(overlaytest.Git(t, p.origin, p.env, "rev-parse", plugin+"^")); parent != released {
		t.Errorf("the commit of the plugin follows %s, want %s, which v4.0.0 tags", parent, released)
	}
	if p.ref("refs/heads/main") != main {
		t.Error("main moved")
	}
	if manifest := p.at("stable", p.manifest); !strings.Contains(manifest, `"version": "4.0.0"`) {
		t.Errorf("manifest: %s", manifest)
	}
	if market := p.at("stable", p.market); !strings.Contains(market, `"source": "./plugins/trysm"`) {
		t.Errorf("marketplace: %s", market)
	}
	release := p.at("stable", plugingen.Dir+"/"+plugingen.ReleaseFile)
	if !strings.HasPrefix(release, "url https://github.com/owner/repo/releases/download/v4.0.0\n") {
		t.Errorf("release file: %s", release)
	}
	// The checksums the plugin carries are those of the files that are on the release, one for each target.
	for _, target := range plugingen.Targets {
		asset := "trysm-" + target
		data, err := os.ReadFile(filepath.Join(p.gh, "v4.0.0", asset))
		if err != nil {
			t.Fatal(err)
		}
		if want := "engine " + target + " cgo=0\n"; string(data) != want {
			t.Errorf("%s holds %q, want %q", asset, data, want)
		}
		sum := sha256.Sum256(data)
		if line := hex.EncodeToString(sum[:]) + "  " + asset + "\n"; !strings.Contains(release, line) {
			t.Errorf("the release file lacks %q:\n%s", line, release)
		}
	}
	if _, err := os.Stat(filepath.Join(p.gh, "v4.0.0", "checksums.txt")); err != nil {
		t.Error("checksums.txt is not on the release")
	}
	if calls := p.calls(); !strings.Contains(calls, "release create v4.0.0 --verify-tag") || strings.Contains(calls, "--prerelease") {
		t.Errorf("gh was asked:\n%s", calls)
	}
}

// A run again, such as a re-run of the workflow, changes nothing that is published, and one of an older
// release does not take stable back.
func TestPublishReleaseAgainChangesNothingAndStableFollowsTheNewest(t *testing.T) {
	p := newPublication(t)
	p.tag("v4.0.0")
	p.mustPublish("v4.0.0")
	first, calls := p.ref("refs/heads/stable"), p.calls()

	p.mustPublish("v4.0.0")
	if p.ref("refs/heads/stable") != first || p.calls() != calls {
		t.Errorf("a second run changed stable or the release:\n%s", p.calls())
	}

	p.tag("v4.10.0")
	p.mustPublish("v4.10.0")
	newest := p.ref("refs/heads/stable")
	if newest == first || newest != p.ref("refs/tags/trysm--v4.10.0") {
		t.Fatalf("stable is at %s, want the commit of v4.10.0", newest)
	}
	p.mustPublish("v4.0.0")
	if p.ref("refs/heads/stable") != newest {
		t.Error("a run of v4.0.0 took stable back")
	}
}

// What stops half way leaves no plugin tag and no stable, so the next run does it all.
func TestPublishReleaseThatFailedIsFinishedByTheNextRun(t *testing.T) {
	p := newPublication(t)
	p.tag("v4.0.0")
	if err := os.WriteFile(filepath.Join(p.gh, "fail-upload"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := p.publish("v4.0.0"); err == nil {
		t.Fatalf("publish passed with a failed upload:\n%s", out)
	}
	if p.ref("refs/tags/trysm--v4.0.0") != "" || p.ref("refs/heads/stable") != "" {
		t.Fatal("the plugin was published without its binaries")
	}

	if err := os.Remove(filepath.Join(p.gh, "fail-upload")); err != nil {
		t.Fatal(err)
	}
	p.mustPublish("v4.0.0")
	if p.ref("refs/heads/stable") == "" {
		t.Error("stable was not published")
	}
}

// A trial runs everything a release runs but the move of stable, so it reaches no user.
func TestPublishReleaseOfATestTagDoesNotMoveStable(t *testing.T) {
	p := newPublication(t)
	p.tag("release-test-1")
	p.mustPublish("release-test-1")

	if p.ref("refs/tags/trysm--release-test-1") == "" || p.ref("refs/heads/stable") != "" {
		t.Errorf("tag %q, stable %q: want the tag and no stable", p.ref("refs/tags/trysm--release-test-1"), p.ref("refs/heads/stable"))
	}
	if manifest := p.at("trysm--release-test-1", p.manifest); !strings.Contains(manifest, `"version": "0.0.0-test.1"`) {
		t.Errorf("manifest: %s", manifest)
	}
	if calls := p.calls(); !strings.Contains(calls, "--prerelease") {
		t.Errorf("the release is not a prerelease:\n%s", calls)
	}
}

func TestPublishReleaseRefusesAnotherTagAndAnotherCommit(t *testing.T) {
	p := newPublication(t)
	p.tag("v4.0.0")
	script := filepath.Join(overlaytest.RepoRoot(t), ".github", "scripts", "publish-release.sh")
	for _, tag := range []string{"", "v4", "v4.0.0-rc1", "release-test-x", "main"} {
		if out, err := overlaytest.Combined(t, script, p.env, p.work, tag); err == nil {
			t.Errorf("%q was published:\n%s", tag, out)
		}
	}
	p.tag("v4.0.1")
	// v4.0.1 is checked out: publishing v4.0.0 from it would ship another commit under that version.
	if out, err := overlaytest.Combined(t, script, p.env, p.work, "v4.0.0"); err == nil {
		t.Errorf("v4.0.0 was published from the commit of v4.0.1:\n%s", out)
	}
	if p.calls() != "" {
		t.Errorf("gh was asked:\n%s", p.calls())
	}
}
