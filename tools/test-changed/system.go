package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type systemEnv struct{}

func (systemEnv) TopLevel(dir string) (string, error) {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse --show-toplevel: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Changed lists the files that differ between the merge-base of base and HEAD
// and the working tree, plus untracked files. Renames are listed by both paths.
func (systemEnv) Changed(root, base string) ([]string, error) {
	mb, err := git(root, "merge-base", base, "HEAD")
	if err != nil {
		return nil, fmt.Errorf("git merge-base %s HEAD: %w", base, err)
	}
	diff, err := git(root, "diff", "--name-only", "--no-renames", strings.TrimSpace(mb))
	if err != nil {
		return nil, err
	}
	untracked, err := git(root, "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var files []string
	for _, f := range strings.Split(diff+"\n"+untracked, "\n") {
		if f = strings.TrimSpace(f); f != "" && !seen[f] {
			seen[f] = true
			files = append(files, f)
		}
	}
	sort.Strings(files)
	return files, nil
}

func git(root string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%v (%s)", err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

var replaceLocal = regexp.MustCompile(`(?m)^\s*(?:replace\s+)?\S+(?:\s+\S+)?\s*=>\s*(\.{1,2}/\S*)\s*$`)

// Modules finds every go.mod under root, with its local replace targets.
func (systemEnv) Modules(root string) ([]Module, error) {
	var mods []Module
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "testdata":
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() != "go.mod" {
			return nil
		}
		dir, _ := filepath.Rel(root, filepath.Dir(p))
		dir = filepath.ToSlash(dir)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		m := Module{Dir: dir}
		for _, hit := range replaceLocal.FindAllStringSubmatch(string(data), -1) {
			m.Replaces = append(m.Replaces, path.Clean(path.Join(dir, hit[1])))
		}
		mods = append(mods, m)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(mods, func(i, j int) bool { return mods[i].Dir < mods[j].Dir })
	if len(mods) == 0 {
		return nil, fmt.Errorf("no go.mod under %s", root)
	}
	return mods, nil
}

// Graph reads `go list -json ./...` of the module.
func (systemEnv) Graph(root, module string) (Graph, error) {
	modDir := filepath.Join(root, filepath.FromSlash(module))
	cmd := exec.Command("go", "list", "-e", "-json=ImportPath,Dir,Imports,TestImports,XTestImports", "./...")
	cmd.Dir = modDir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %v (%s)", err, strings.TrimSpace(stderr.String()))
	}
	type pkg struct {
		ImportPath, Dir                    string
		Imports, TestImports, XTestImports []string
	}
	var pkgs []pkg
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p pkg
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}
		pkgs = append(pkgs, p)
	}
	dirOf := map[string]string{}
	for _, p := range pkgs {
		rel, err := filepath.Rel(modDir, p.Dir)
		if err != nil {
			return nil, err
		}
		dirOf[p.ImportPath] = filepath.ToSlash(rel)
	}
	g := Graph{}
	for _, p := range pkgs {
		from := dirOf[p.ImportPath]
		g[from] = nil
		for _, list := range [][]string{p.Imports, p.TestImports, p.XTestImports} {
			for _, imp := range list {
				if to, ok := dirOf[imp]; ok {
					g[from] = append(g[from], to)
				}
			}
		}
	}
	return g, nil
}

func (systemEnv) Test(root, module string, pkgs []string, out io.Writer) error {
	cmd := exec.Command("go", append([]string{"test", "-count=1"}, pkgs...)...)
	cmd.Dir = filepath.Join(root, filepath.FromSlash(module))
	w := bufio.NewWriter(out)
	defer w.Flush()
	cmd.Stdout, cmd.Stderr = w, w
	return cmd.Run()
}
