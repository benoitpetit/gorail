package audit

import (
	"os"
	"path/filepath"
	"strings"
)

// auditGoMods flags replace directives in every module of the tree.
func auditGoMods(root string, mods []moduleInfo) []Finding {
	var out []Finding
	for _, m := range mods {
		rel, err := filepath.Rel(root, filepath.Join(m.dir, "go.mod"))
		if err != nil {
			rel = filepath.Join(m.dir, "go.mod")
		}
		out = append(out, auditGoMod(m.dir, filepath.ToSlash(rel))...)
	}
	return out
}

// auditGoMod flags replace directives that point outside the workspace.
func auditGoMod(dir, rel string) []Finding {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return nil
	}
	var out []Finding
	inBlock := false
	for i, line := range strings.Split(string(data), "\n") {
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, "replace ("):
			inBlock = true
		case inBlock && t == ")":
			inBlock = false
		case strings.HasPrefix(t, "replace ") || (inBlock && t != "" && !strings.HasPrefix(t, "//")):
			if replaceIsLocal(t) {
				continue // sibling module inside the workspace
			}
			out = append(out, Finding{
				Rule: "REPLACE_DIRECTIVE", Severity: SevWarn, File: rel, Line: i + 1,
				Message: "replace directive in go.mod; make sure it is not committed by accident",
			})
		}
	}
	return out
}

// replaceIsLocal reports a replace whose target is a relative path.
func replaceIsLocal(line string) bool {
	i := strings.Index(line, "=>")
	if i < 0 {
		return false
	}
	target := strings.TrimSpace(line[i+2:])
	return strings.HasPrefix(target, "./") || strings.HasPrefix(target, "../")
}
