package plugingen_test

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen"
)

// download is one plugin install the download hook runs in: the release it names, served here, and the
// plugin's data folder.
type download struct {
	t          *testing.T
	script     string
	root, data string
	server     *httptest.Server
	mu         sync.Mutex
	requests   []string
	// serve is what each asset holds; sums is what the release file says they hold.
	serve map[string]string
}

func newDownload(t *testing.T) *download {
	t.Helper()
	for _, tool := range []string{"sh", "curl"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("no %s on PATH", tool)
		}
	}
	d := &download{t: t, root: t.TempDir(), data: filepath.Join(t.TempDir(), "with space"), serve: map[string]string{}}
	files, err := plugingen.Files(overlaytest.RepoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(files, func(f plugingen.File) bool { return f.Path == "hooks/fetch-engine.sh" })
	if i < 0 {
		t.Fatal("the plugin holds no hooks/fetch-engine.sh")
	}
	d.script = filepath.Join(d.root, "hooks", "fetch-engine.sh")
	write(t, d.script, string(files[i].Content))
	d.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d.mu.Lock()
		defer d.mu.Unlock()
		d.requests = append(d.requests, r.URL.Path)
		content, ok := d.serve[strings.TrimPrefix(r.URL.Path, "/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(content))
	}))
	t.Cleanup(d.server.Close)
	d.release("v1")
	return d
}

// release makes the plugin be that of a release whose binaries hold their target and mark.
func (d *download) release(mark string) {
	d.t.Helper()
	d.mu.Lock()
	defer d.mu.Unlock()
	file := "url " + d.server.URL + "\n"
	for _, target := range plugingen.Targets {
		asset := brand.EngineBinaryName + "-" + target
		d.serve[asset] = "#!/bin/sh\necho " + target + " " + mark + "\n"
		sum := sha256.Sum256([]byte(d.serve[asset]))
		file += hex.EncodeToString(sum[:]) + "  " + asset + "\n"
	}
	write(d.t, filepath.Join(d.root, filepath.FromSlash(plugingen.ReleaseFile)), file)
}

// run runs the hook with PATH, and says how it ended and what it printed.
func (d *download) run(path string) (code int, output string) {
	d.t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil {
		d.t.Fatal(err)
	}
	cmd := exec.Command(sh, d.script)
	cmd.Env = []string{"PATH=" + path, "HOME=" + d.t.TempDir(), "CLAUDE_PLUGIN_ROOT=" + d.root, "CLAUDE_PLUGIN_DATA=" + d.data}
	out, err := cmd.CombinedOutput()
	if exit, ok := err.(*exec.ExitError); ok {
		return exit.ExitCode(), string(out)
	}
	if err != nil {
		d.t.Fatal(err)
	}
	return 0, string(out)
}

// engine is what the data folder holds as the engine, "" when there is none.
func (d *download) engine() string {
	d.t.Helper()
	data, err := os.ReadFile(filepath.Join(d.data, "bin", brand.EngineBinaryName))
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		d.t.Fatal(err)
	}
	return string(data)
}

// leftovers are the files of the data folder's bin beside the engine.
func (d *download) leftovers() []string {
	d.t.Helper()
	entries, err := os.ReadDir(filepath.Join(d.data, "bin"))
	if err != nil && !os.IsNotExist(err) {
		d.t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if e.Name() != brand.EngineBinaryName {
			out = append(out, e.Name())
		}
	}
	return out
}

// machine is a PATH whose uname answers system and arch.
func machine(t *testing.T, system, arch string) string {
	t.Helper()
	dir := t.TempDir()
	stub := "#!/bin/sh\ncase $1 in -s) echo " + system + " ;; -m) echo " + arch + " ;; esac\n"
	if err := os.WriteFile(filepath.Join(dir, "uname"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir + string(os.PathListSeparator) + os.Getenv("PATH")
}

func TestFetchEngineInstallsTheBinaryOfThisMachineOnce(t *testing.T) {
	d := newDownload(t)
	code, out := d.run(os.Getenv("PATH"))
	if code != 0 || out != "" {
		t.Fatalf("exit %d, output %q: want 0 and nothing, since the output of a SessionStart hook reaches the context", code, out)
	}
	want := "#!/bin/sh\necho " + runtime.GOOS + "-" + runtime.GOARCH + " v1\n"
	if d.engine() != want {
		t.Errorf("engine = %q, want %q", d.engine(), want)
	}
	info, err := os.Stat(filepath.Join(d.data, "bin", brand.EngineBinaryName))
	if err != nil || info.Mode()&0o111 == 0 {
		t.Errorf("the engine cannot be run: %v, %v", info, err)
	}
	if left := d.leftovers(); len(left) != 0 {
		t.Errorf("left over: %v", left)
	}

	if code, out := d.run(os.Getenv("PATH")); code != 0 || out != "" || len(d.requests) != 1 {
		t.Errorf("the second session: exit %d, output %q, requests %v: want no second download", code, out, d.requests)
	}
}

func TestFetchEngineAsksForTheTargetOfTheMachine(t *testing.T) {
	for _, tc := range []struct{ system, arch, target string }{
		{"Linux", "x86_64", "linux-amd64"},
		{"Linux", "aarch64", "linux-arm64"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			d := newDownload(t)
			if code, out := d.run(machine(t, tc.system, tc.arch)); code != 0 {
				t.Fatalf("exit %d: %s", code, out)
			}
			if !strings.Contains(d.engine(), tc.target) {
				t.Errorf("engine = %q, want that of %s", d.engine(), tc.target)
			}
		})
	}
}

// Exit 2 is what makes Claude Code show the message of a SessionStart hook to the user. trysm runs on
// Linux only (trysm-launch-45).
func TestFetchEngineSaysThereIsNoEngineForAnotherMachine(t *testing.T) {
	for _, tc := range []struct {
		system, arch string
		says         []string
	}{
		{"Darwin", "x86_64", []string{"Darwin", "trysm runs on Linux only"}},
		{"Darwin", "arm64", []string{"Darwin", "trysm runs on Linux only"}},
		{"MINGW64_NT-10.0", "x86_64", []string{"MINGW64_NT-10.0", "trysm runs on Linux only"}},
		{"Linux", "riscv64", []string{"riscv64"}},
	} {
		t.Run(tc.system+"-"+tc.arch, func(t *testing.T) {
			d := newDownload(t)
			code, out := d.run(machine(t, tc.system, tc.arch))
			if code != 2 {
				t.Errorf("exit %d, output %q: want 2", code, out)
			}
			for _, says := range tc.says {
				if !strings.Contains(out, says) {
					t.Errorf("output %q: want a message that says %q", out, says)
				}
			}
			if d.engine() != "" || len(d.requests) != 0 {
				t.Errorf("engine %q, requests %v: want neither", d.engine(), d.requests)
			}
		})
	}
}

func TestFetchEngineRefusesAWrongChecksum(t *testing.T) {
	d := newDownload(t)
	for asset := range d.serve {
		d.serve[asset] = "#!/bin/sh\necho tampered\n"
	}
	code, out := d.run(os.Getenv("PATH"))
	if code != 2 || !strings.Contains(out, "checksum") {
		t.Errorf("exit %d, output %q: want 2 and a message about the checksum", code, out)
	}
	if d.engine() != "" || len(d.leftovers()) != 0 {
		t.Errorf("engine %q, left over %v: want nothing installed", d.engine(), d.leftovers())
	}
}

// An update or a rollback changes the release file, and the engine follows; one that cannot be downloaded
// or has the wrong checksum leaves the engine that is there.
func TestFetchEngineFollowsTheReleaseAndKeepsTheEngineWhenItCannot(t *testing.T) {
	d := newDownload(t)
	if code, out := d.run(os.Getenv("PATH")); code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	first := d.engine()

	d.release("v2")
	served := d.serve
	d.serve = map[string]string{}
	if code, out := d.run(os.Getenv("PATH")); code != 2 || !strings.Contains(out, "download") {
		t.Errorf("a release with no assets: exit %d, output %q", code, out)
	}
	if d.engine() != first {
		t.Errorf("a failed download changed the engine: %q", d.engine())
	}

	d.serve = map[string]string{}
	for asset := range served {
		d.serve[asset] = "tampered"
	}
	if code, _ := d.run(os.Getenv("PATH")); code != 2 || d.engine() != first {
		t.Errorf("a wrong checksum: exit %d, engine %q", code, d.engine())
	}

	d.serve = served
	if code, out := d.run(os.Getenv("PATH")); code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	if !strings.Contains(d.engine(), "v2") {
		t.Errorf("engine = %q, want that of the new release", d.engine())
	}
	if left := d.leftovers(); len(left) != 0 {
		t.Errorf("left over: %v", left)
	}
}

// What says the engine is the release's is the engine itself, so one that is not, such as what a stopped
// or concurrent update left, is replaced.
func TestFetchEngineReplacesAnEngineThatIsNotTheReleases(t *testing.T) {
	d := newDownload(t)
	if code, out := d.run(os.Getenv("PATH")); code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	installed := d.engine()
	write(t, filepath.Join(d.data, "bin", brand.EngineBinaryName), "another engine")
	if err := os.Chmod(filepath.Join(d.data, "bin", brand.EngineBinaryName), 0o755); err != nil {
		t.Fatal(err)
	}
	if code, out := d.run(os.Getenv("PATH")); code != 0 || d.engine() != installed {
		t.Errorf("exit %d, output %q, engine %q: want the release's again", code, out, d.engine())
	}
}

// Whatever stops the install, the exit is 2: with another status Claude Code does not show why.
func TestFetchEngineSaysWhyWhenItCannotWrite(t *testing.T) {
	d := newDownload(t)
	// A file where the folder goes: mkdir fails for any user, root included.
	write(t, d.data, "not a folder")
	code, out := d.run(os.Getenv("PATH"))
	if code != 2 || !strings.Contains(out, "trysm: cannot write") {
		t.Errorf("exit %d, output %q: want 2 and the reason", code, out)
	}
}

func TestFetchEngineSaysWhyWhenNothingCanHash(t *testing.T) {
	d := newDownload(t)
	code, out := d.run(toolsOnly(t, "curl", "mkdir", "mktemp", "rm", "sed", "awk", "chmod", "mv", "uname"))
	if code != 2 || !strings.Contains(out, "trysm: cannot compute a sha256") || d.engine() != "" {
		t.Errorf("exit %d, output %q, engine %q: want 2, the reason and no engine", code, out, d.engine())
	}
}

// toolsOnly is a PATH that holds the tools named and nothing else.
func toolsOnly(t *testing.T, tools ...string) string {
	t.Helper()
	bin := t.TempDir()
	for _, tool := range tools {
		path, err := exec.LookPath(tool)
		if err != nil {
			t.Skipf("no %s on PATH", tool)
		}
		if err := os.Symlink(path, filepath.Join(bin, tool)); err != nil {
			t.Fatal(err)
		}
	}
	return bin
}

// A checkout, which --plugin-dir loads, is of no release: there is nothing to download.
func TestFetchEngineDoesNothingWithoutAReleaseFile(t *testing.T) {
	d := newDownload(t)
	if err := os.Remove(filepath.Join(d.root, filepath.FromSlash(plugingen.ReleaseFile))); err != nil {
		t.Fatal(err)
	}
	if code, out := d.run(os.Getenv("PATH")); code != 0 || out != "" {
		t.Errorf("exit %d, output %q: want 0 and nothing", code, out)
	}
	if _, err := os.Stat(d.data); !os.IsNotExist(err) || len(d.requests) != 0 {
		t.Errorf("data folder %v, requests %v: want neither", err, d.requests)
	}
}

// A Linux with shasum and no sha256sum still installs the engine.
func TestFetchEngineChecksWithShasumWhereThereIsNoSha256sum(t *testing.T) {
	d := newDownload(t)
	bin := toolsOnly(t, "awk", "chmod", "curl", "mkdir", "mktemp", "mv", "rm", "sed", "shasum", "uname")
	if code, out := d.run(bin); code != 0 || d.engine() == "" {
		t.Errorf("exit %d, output %q, engine %q", code, out, d.engine())
	}
}
