package identity

import "strings"

// MemoryProjectName is the name the memory store gives the project whose shared identity is project:
// memorycard names a project by its repository, which is the last segment of the path its origin
// remote names, and, where there is no remote, the name of the directory, which the shared identity
// already is. So it is the last segment of project, and project itself when it has no slash. The case
// is kept. (Engram named a project the same way, and the rule is the one C23 decision 3 of M2 fixed.)
//
// It exists for the memory gate's project check (wired by M4 in engine/cmd), which compares the
// project a memory read names with MemoryProjectName of the workflow's identity by exact equality.
func MemoryProjectName(project string) string {
	if i := strings.LastIndex(project, "/"); i >= 0 {
		return project[i+1:]
	}
	return project
}
