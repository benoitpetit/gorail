package skills

import (
	"io/fs"
	"testing"
)

func TestEmbeddedSkillFiles(t *testing.T) {
	want := []string{
		"gorail/SKILL.md",
		"gorail/assets/ci.yml", "gorail/assets/gitignore", "gorail/assets/golangci.yml", "gorail/assets/justfile",
		"gorail/references/agent-pitfalls.md", "gorail/references/build-and-cache.md",
		"gorail/references/fast-iteration.md", "gorail/references/idiomatic-and-lints.md",
		"gorail/references/module-stack.md", "gorail/references/porting-to-go.md",
		"gorail/references/project-templates.md",
		"gorail/references/release-and-sync.md",
	}
	for _, p := range want {
		if _, err := fs.Stat(FS, p); err != nil {
			t.Errorf("missing %s", p)
		}
	}
}
