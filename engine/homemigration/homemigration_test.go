package homemigration

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func write(t *testing.T, path, body string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

func holds(t *testing.T, path, body string, mode os.FileMode) {
	t.Helper()
	data, err := os.ReadFile(path)
	info, serr := os.Stat(path)
	if err != nil || serr != nil || string(data) != body || info.Mode().Perm() != mode {
		t.Errorf("%s = %q mode %v (%v, %v), want %q mode %v", path, data, info, err, serr, body, mode)
	}
}

func linksTo(t *testing.T, path, target string) {
	t.Helper()
	if got, err := os.Readlink(path); err != nil || got != target {
		t.Errorf("%s links to %q (%v), want %q", path, got, err, target)
	}
}

func isAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Errorf("%s is there (%v), want nothing", path, err)
	}
}

func aMove(t *testing.T) Move {
	t.Helper()
	dir := t.TempDir()
	return Move{From: filepath.Join(dir, "old"), To: filepath.Join(dir, "new")}
}

func TestMovesNamesTheDataDirectoryAndTheStateDirectory(t *testing.T) {
	got := Moves("/home/x", "/home/x/.local/state")

	want := []Move{
		{From: "/home/x/.labdrian-overlay", To: "/home/x/.trysm"},
		{From: "/home/x/.local/state/labdrian", To: "/home/x/.local/state/trysm"},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("Moves = %v, want %v", got, want)
	}
	if got := Moves("", "relative/state"); len(got) != 0 {
		t.Errorf("Moves with no absolute root = %v, want none", got)
	}
}

func TestApplyMovesTheDirectoryOnceAndKeepsItsFiles(t *testing.T) {
	m := aMove(t)
	write(t, filepath.Join(m.From, "state.json"), "state", 0o600)
	write(t, filepath.Join(m.From, "bin", "tool"), "tool", 0o755)

	moved, err := Apply(m)
	again, againErr := Apply(m)

	if !moved || err != nil {
		t.Fatalf("Apply = %v, %v, want it moved", moved, err)
	}
	if again || againErr != nil {
		t.Errorf("Apply again = %v, %v, want nothing to do", again, againErr)
	}
	holds(t, filepath.Join(m.To, "state.json"), "state", 0o600)
	holds(t, filepath.Join(m.To, "bin", "tool"), "tool", 0o755)
	linksTo(t, m.From, "new")
	holds(t, filepath.Join(m.From, "state.json"), "state", 0o600)
}

func TestApplyDoesNothingWhereThereIsNoOldDirectory(t *testing.T) {
	for name, arrange := range map[string]func(Move){
		"a fresh home":                        func(Move) {},
		"only the new directory":              func(m Move) { write(t, filepath.Join(m.To, "f"), "f", 0o600) },
		"a file under the old name":           func(m Move) { write(t, m.From, "f", 0o600) },
		"a link to a new directory that went": func(m Move) { _ = os.Symlink("new", m.From) },
	} {
		t.Run(name, func(t *testing.T) {
			m := aMove(t)
			arrange(m)
			before, _ := os.ReadDir(filepath.Dir(m.From))

			moved, err := Apply(m)

			after, _ := os.ReadDir(filepath.Dir(m.From))
			if moved || err != nil || len(after) != len(before) {
				t.Errorf("Apply = %v, %v with %d entries after %d, want nothing done", moved, err, len(after), len(before))
			}
		})
	}
}

func TestApplyLeavesBothWhenBothExist(t *testing.T) {
	for name, arrange := range map[string]func(Move){
		"two directories":               func(m Move) { write(t, filepath.Join(m.To, "mine"), "new", 0o600) },
		"an empty new directory":        func(m Move) { _ = os.MkdirAll(m.To, 0o700) },
		"a new name that is a file":     func(m Move) { write(t, m.To, "file", 0o600) },
		"a new name that leads nowhere": func(m Move) { _ = os.Symlink("gone", m.To) },
	} {
		t.Run(name, func(t *testing.T) {
			m := aMove(t)
			write(t, filepath.Join(m.From, "mine"), "old", 0o600)
			arrange(m)

			moved, err := Apply(m)

			if moved || !errors.Is(err, ErrBothExist) {
				t.Errorf("Apply = %v, %v, want ErrBothExist and nothing moved", moved, err)
			}
			holds(t, filepath.Join(m.From, "mine"), "old", 0o600)
			if info, err := os.Lstat(m.From); err != nil || !info.IsDir() {
				t.Errorf("the old directory is not the directory it was (%v)", err)
			}
		})
	}
}

func TestApplyMovesALinkAsTheLinkItIs(t *testing.T) {
	m := aMove(t)
	elsewhere := t.TempDir()
	write(t, filepath.Join(elsewhere, "f"), "f", 0o600)
	if err := os.Symlink(elsewhere, m.From); err != nil {
		t.Fatal(err)
	}

	moved, err := Apply(m)

	if !moved || err != nil {
		t.Fatalf("Apply = %v, %v, want it moved", moved, err)
	}
	linksTo(t, m.To, elsewhere)
	linksTo(t, m.From, "new")
	holds(t, filepath.Join(m.From, "f"), "f", 0o600)
}

func TestApplyOfOneMoveByManyAtOnceMovesItOnce(t *testing.T) {
	for round := 0; round < 50; round++ {
		m := aMove(t)
		write(t, filepath.Join(m.From, "f"), "f", 0o600)
		var wg sync.WaitGroup
		moved, errs := make([]bool, 8), make([]error, 8)
		for i := range moved {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				moved[i], errs[i] = Apply(m)
			}(i)
		}

		wg.Wait()

		count := 0
		for i := range moved {
			if errs[i] != nil {
				t.Fatalf("Apply = %v, want no error from any of them", errs[i])
			}
			if moved[i] {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("%d of them moved it, want one", count)
		}
		linksTo(t, m.From, "new")
		holds(t, filepath.Join(m.To, "f"), "f", 0o600)
		isAbsent(t, filepath.Join(m.To, "old"))
	}
}
