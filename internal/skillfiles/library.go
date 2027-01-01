// Package skillfiles reads the files that come with a skill of Claude Code, which its
// SKILL.md refers to: references, templates and scripts. It finds the folder of a skill by
// its name and reads nothing outside it, or outside the plugin it belongs to. It runs
// nothing and writes nothing.
package skillfiles

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	skillFile = "SKILL.md"
	// maxDepth is how far below the folder of a plugin a skill can be. Plugins name other
	// folders than "skills", and group theirs.
	maxDepth = 5
	// maxFolders bounds the search in a plugin that is a whole repository.
	maxFolders = 5000
	// maxHead is as much of a SKILL.md as is read for its name.
	maxHead = 64 << 10
)

// skippedFolders are never part of a skill. The configuration of git can hold a token.
var skippedFolders = []string{".git", "node_modules"}

// What can go wrong. The texts hold no path of this computer that was not asked for.
var (
	// ErrNoFolder means that the skill has no folder, as one that is a single file.
	ErrNoFolder = errors.New("the skill has no folder")
	// ErrNoFile means that the path leads to nothing in the skill. One outside it is told
	// in the same way, so that nobody learns what else is on this computer.
	ErrNoFile = errors.New("no such file in the skill")
)

// Skill is which one to look for.
//
//	skillfiles.Skill{Name: "superpowers:brainstorming", PluginFolder: "/home/me/.claude/plugins/cache/x"}
type Skill struct {
	// Name is the one Claude Code lists.
	Name string
	// PluginFolder is where its plugin is installed, and empty for a skill of the user.
	PluginFolder string
}

// Library is the skills on this computer.
//
//	library := skillfiles.NewLibrary(skillfiles.UserFolder(os.Getenv("CLAUDE_CONFIG_DIR"), home))
type Library struct{ own string }

// NewLibrary returns the library whose skills of the user are in the folder own.
//
//	library := skillfiles.NewLibrary("/home/me/.claude/skills")
func NewLibrary(own string) Library { return Library{own: own} }

// UserFolder is where Claude Code keeps the skills of the user. configured is the value of
// CLAUDE_CONFIG_DIR, which can be empty.
//
//	skillfiles.UserFolder("", "/home/me") // "/home/me/.claude/skills"
func UserFolder(configured, home string) string {
	if configured != "" {
		return filepath.Join(configured, "skills")
	}
	return filepath.Join(home, ".claude", "skills")
}

// Find returns the folder of a skill. It fails with ErrNoFolder.
//
//	folder, err := library.Find(skillfiles.Skill{Name: "disk-check"})
func (l Library) Find(skill Skill) (Folder, error) {
	if skill.PluginFolder == "" {
		return l.findOwn(skill.Name)
	}
	_, inPlugin, _ := strings.Cut(skill.Name, ":")
	name := inPlugin[strings.LastIndex(inPlugin, ":")+1:]
	plugin, err := filepath.EvalSymlinks(skill.PluginFolder)
	if err != nil || !filepath.IsAbs(plugin) {
		return Folder{}, fmt.Errorf("%w: %q", ErrNoFolder, skill.Name)
	}
	found, err := findBelow(plugin, name, maxDepth)
	if err != nil {
		return Folder{}, err
	}
	// Skills refer to what they share, as in "../../CONNECTORS.md".
	if isWithin(found.path, plugin) {
		found.boundary = plugin
	}
	return found, nil
}

func (l Library) findOwn(name string) (Folder, error) { return findBelow(l.own, name, 1) }

// findBelow looks level by level, so the skill nearest to root counts.
func findBelow(root, name string, depth int) (Folder, error) {
	if name == "" {
		return Folder{}, fmt.Errorf("%w: expected the name of a skill", ErrNoFolder)
	}
	level, seen := []string{root}, 0
	for range depth {
		var next []string
		for _, folder := range level {
			next = append(next, foldersIn(folder)...)
		}
		for _, folder := range next {
			if isSkillNamed(folder, name) {
				return openFolder(folder)
			}
		}
		if seen += len(next); seen > maxFolders {
			break
		}
		level = next
	}
	return Folder{}, fmt.Errorf("%w: %q", ErrNoFolder, name)
}

// foldersIn follows links: a skill is often one to a folder elsewhere.
func foldersIn(folder string) []string {
	entries, _ := os.ReadDir(folder)
	var folders []string
	for _, entry := range entries {
		path := filepath.Join(folder, entry.Name())
		if slices.Contains(skippedFolders, entry.Name()) {
			continue
		}
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			folders = append(folders, path)
		}
	}
	return folders
}

// isSkillNamed knows a skill by its folder too, as Claude Code does.
func isSkillNamed(folder, name string) bool {
	file, err := os.Open(filepath.Join(folder, skillFile))
	if err != nil {
		return false
	}
	defer func() { _ = file.Close() }()
	return filepath.Base(folder) == name || declaredName(file) == name
}

// declaredName reads the name between the two lines of dashes that a SKILL.md begins with.
func declaredName(text io.Reader) string {
	lines := bufio.NewScanner(io.LimitReader(text, maxHead))
	lines.Buffer(nil, maxHead)
	if !lines.Scan() || strings.TrimSpace(lines.Text()) != "---" {
		return ""
	}
	for lines.Scan() && strings.TrimSpace(lines.Text()) != "---" {
		if name, isName := strings.CutPrefix(lines.Text(), "name:"); isName {
			return strings.Trim(strings.TrimSpace(name), `"'`)
		}
	}
	return ""
}

func isWithin(path, folder string) bool {
	return path == folder || strings.HasPrefix(path, folder+string(filepath.Separator))
}
