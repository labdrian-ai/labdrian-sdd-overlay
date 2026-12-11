package skills

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Divergence classes for the on-disk cross-check. They are deliberately distinct
// from the registry/manifest classes in validate.go: Diff compares two
// REGISTRATION artifacts against each other, so a skill absent from both reads as
// aligned. DiffOnDisk compares the filesystem against the manifest, which is the
// only way that case becomes visible.
const (
	// DivUnregisteredOnDisk reports a file under skills/ with no deploying
	// manifest row. Such a file is never copied to any runtime target.
	DivUnregisteredOnDisk DivergenceClass = "UNREGISTERED_ON_DISK"
	// DivMissingOnDisk reports a deploying manifest row whose source file is
	// absent from skills/. The deploy step cannot satisfy such a row.
	DivMissingOnDisk DivergenceClass = "MISSING_ON_DISK"
)

// nonSkillRoutes lists the third-column route values that send a manifest row
// somewhere other than skills/. It agrees with ResolveRoutes (routes.go), where any
// other third-column value falls through to the default skill route.
// "skill" is not listed here because it is the default route and IS the skills
// destination, so it must stay out of this exclusion set. The same holds for "claude-skill": it is a
// skills row copied for Claude Code alone, so the on-disk check still expects it under skills/.
var nonSkillRoutes = map[string]bool{
	"agent":        true,
	"output-style": true,
}

// DeployableManifestPaths parses a manifest and returns the set of row paths that
// route to skills/, keyed by the row path exactly as written.
//
// It agrees with ResolveRoutes, which is the single source of truth for row →
// routing (the overlay script asks the engine for it), on what goes to skills/:
//   - Blank lines and lines starting with '#' are skipped.
//   - A row needs at least two fields; the first is the path.
//   - A third column of "agent" or "output-style" routes
//     outside skills/. Any other third-column value falls through to the skill route.
//   - On the skill route, a path with no '/' is a root-level bookkeeping row and
//     a path whose first segment is "engine" is overlay infra. Both are tracked
//     for diff purposes only and are never deployed.
func DeployableManifestPaths(r io.Reader) (map[string]struct{}, error) {
	paths := make(map[string]struct{})
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		rowPath := fields[0]

		if len(fields) >= 3 && nonSkillRoutes[fields[2]] {
			continue
		}

		slashIdx := strings.IndexByte(rowPath, '/')
		if slashIdx < 0 {
			continue
		}
		if rowPath[:slashIdx] == "engine" {
			continue
		}

		paths[rowPath] = struct{}{}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("ondisk: read manifest: %w", err)
	}
	return paths, nil
}

// DiffOnDisk cross-checks the files actually present under skills/ against the
// manifest rows that deploy from it, in both directions. It performs a full scan
// and never stops at the first divergence. Results are ordered: unregistered
// files first in disk order, then missing sources in sorted row order.
func DiffOnDisk(diskPaths []string, manifestPaths map[string]struct{}) []Divergence {
	var divs []Divergence

	onDisk := make(map[string]struct{}, len(diskPaths))
	for _, p := range diskPaths {
		onDisk[p] = struct{}{}
		if _, ok := manifestPaths[p]; !ok {
			divs = append(divs, Divergence{
				Class: DivUnregisteredOnDisk,
				Path:  p,
				Detail: fmt.Sprintf(
					"skills/%s exists on disk but no overlay.manifest row deploys it; add a row for %q to overlay.manifest to register it",
					p, p,
				),
			})
		}
	}

	var missing []string
	for p := range manifestPaths {
		if _, ok := onDisk[p]; !ok {
			missing = append(missing, p)
		}
	}
	sort.Strings(missing)
	for _, p := range missing {
		divs = append(divs, Divergence{
			Class: DivMissingOnDisk,
			Path:  p,
			Detail: fmt.Sprintf(
				"overlay.manifest deploys %q but skills/%s does not exist; remove the %q row from overlay.manifest, or restore the missing file",
				p, p, p,
			),
		})
	}

	return divs
}
