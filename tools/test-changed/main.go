// Command test-changed runs `go test` only on the modules and packages that
// a diff reaches, and the whole suite on request (trysm-efficiency-8). It is
// not deployed by `labdrian apply`.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const usage = `usage: test-changed [-base REF] [-all] [-plan] [-root DIR]
  -base REF  compare the working tree with the merge-base of REF and HEAD (default HEAD)
  -all       run the whole suite
  -plan      print what would run and stop
  -root DIR  repository root (default: the git top level of the current directory)
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, systemEnv{}))
}

// env is what the tool needs from the machine; tests replace it.
type env interface {
	Changed(root, base string) ([]string, error)
	Modules(root string) ([]Module, error)
	Graph(root, module string) (Graph, error)
	Test(root, module string, pkgs []string, out io.Writer) error
	TopLevel(dir string) (string, error)
}

func run(args []string, stdout, stderr io.Writer, e env) int {
	fs := flag.NewFlagSet("test-changed", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	base := fs.String("base", "HEAD", "")
	all := fs.Bool("all", false, "")
	planOnly := fs.Bool("plan", false, "")
	root := fs.String("root", "", "")
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	if *root == "" {
		cwd, err := os.Getwd()
		if err == nil {
			*root, err = e.TopLevel(cwd)
		}
		if err != nil {
			fmt.Fprintf(stderr, "test-changed: no repository root: %v\nrun it inside the repository or pass -root DIR\n", err)
			return 2
		}
	}
	abs, err := filepath.Abs(*root)
	if err != nil {
		fmt.Fprintf(stderr, "test-changed: %v\n", err)
		return 2
	}
	*root = abs

	modules, err := e.Modules(*root)
	if err != nil {
		fmt.Fprintf(stderr, "test-changed: list modules: %v\npass -root DIR with the repository root\n", err)
		return 2
	}

	var plan Plan
	switch {
	case *all:
		plan = wholePlan(modules, "-all")
	default:
		changed, err := e.Changed(*root, *base)
		if err != nil {
			fmt.Fprintf(stderr, "test-changed: %v\ncheck that %q is a git ref (git rev-parse %s) or run with -all\n", err, *base, *base)
			return 2
		}
		if len(changed) == 0 {
			fmt.Fprintf(stdout, "no changes against %s; nothing to test (use -base main for the branch, or -all)\n", *base)
			return 0
		}
		graphs := map[string]Graph{}
		for _, m := range modules {
			g, err := e.Graph(*root, m.Dir)
			if err != nil {
				fmt.Fprintf(stderr, "test-changed: package graph of %s: %v\nrun it with -all, or fix `go list ./...` in that module\n", m.Dir, err)
				return 2
			}
			graphs[m.Dir] = g
		}
		plan = BuildPlan(modules, graphs, changed)
		fmt.Fprintf(stdout, "%d changed files against %s\n", len(changed), *base)
		if plan.Whole {
			fmt.Fprintf(stdout, "whole suite: %s lies outside every Go module\n", plan.WholeBy)
			plan = wholePlan(modules, plan.WholeBy)
		}
	}
	printPlan(stdout, plan)
	if *planOnly {
		return 0
	}

	failed := 0
	start := time.Now()
	for _, s := range plan.Selections {
		pkgs := []string{"./..."}
		if !s.All {
			pkgs = nil
			for _, p := range s.Packages {
				pkgs = append(pkgs, "./"+strings.TrimPrefix(p, "./"))
			}
			// the module root package is "." and needs no prefix
			for i, p := range pkgs {
				if p == "./." {
					pkgs[i] = "."
				}
			}
		}
		t := time.Now()
		err := e.Test(*root, s.Module, pkgs, stdout)
		status := "ok"
		if err != nil {
			status = "FAIL"
			failed++
		}
		fmt.Fprintf(stdout, "%-4s %s (%.1fs)\n", status, s.Module, time.Since(t).Seconds())
	}
	fmt.Fprintf(stdout, "total %.1fs, %d of %d selected modules failed\n", time.Since(start).Seconds(), failed, len(plan.Selections))
	if failed > 0 {
		return 1
	}
	return 0
}

func wholePlan(modules []Module, why string) Plan {
	p := Plan{}
	for _, m := range modules {
		p.Selections = append(p.Selections, Selection{Module: m.Dir, All: true, Reasons: []string{why}})
	}
	return p
}

func printPlan(w io.Writer, p Plan) {
	for _, s := range p.Selections {
		if s.All {
			fmt.Fprintf(w, "run  %s: all (%s)\n", s.Module, strings.Join(s.Reasons, ", "))
		} else {
			fmt.Fprintf(w, "run  %s: %s\n", s.Module, strings.Join(s.Packages, " "))
		}
	}
	if len(p.Skipped) > 0 {
		fmt.Fprintf(w, "skip %s\n", strings.Join(p.Skipped, ", "))
	}
}
