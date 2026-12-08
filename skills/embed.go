// Package skills embeds the gorail agent skill (SKILL.md, references, assets)
// so the single gorail binary can install it and scaffold from it.
package skills

import "embed"

// FS contains the gorail/ skill directory.
//
//go:embed all:gorail
var FS embed.FS

// Root is the directory name of the skill inside FS.
const Root = "gorail"
