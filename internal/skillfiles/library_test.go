package skillfiles_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/skillfiles"
)

// place writes files below a folder, by their paths from it.
func place(t *testing.T, folder string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func link(t *testing.T, target, path string) {
	t.Helper()
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}

func find(t *testing.T, own string, skill skillfiles.Skill) skillfiles.Folder {
	t.Helper()
	folder, err := skillfiles.NewLibrary(own).Find(skill)
	if err != nil {
		t.Fatalf("Find(%+v) error = %v", skill, err)
	}
	return folder
}

func TestFindKnowsASkillAsClaudeCodeDoes(t *testing.T) {
	own, plugin, elsewhere := t.TempDir(), t.TempDir(), t.TempDir()
	place(t, own, map[string]string{
		"disk/SKILL.md": "---\nname: disk\n---\n", "disk/which.md": "by folder",
		"folder/SKILL.md": "---\ndescription: d\nname: \"declared\"\n---\n", "folder/which.md": "by name",
		"no-skill/which.md": "no",
	})
	place(t, elsewhere, map[string]string{"SKILL.md": "x", "which.md": "by link"})
	link(t, elsewhere, filepath.Join(own, "linked"))
	place(t, plugin, map[string]string{
		"skills/plan/SKILL.md": "x", "skills/plan/which.md": "plugin",
		"other/group/deep/SKILL.md": "x", "other/group/deep/which.md": "grouped",
	})
	for want, skill := range map[string]skillfiles.Skill{
		"by folder": {Name: "disk"}, "by name": {Name: "declared"}, "by link": {Name: "linked"},
		"plugin": {Name: "p:plan", PluginFolder: plugin}, "grouped": {Name: "p:deep", PluginFolder: plugin},
	} {
		if got, err := find(t, own, skill).Look("which.md", 0); err != nil || got.Text != want {
			t.Errorf("%+v: Look() = %+v, %v, want %q", skill, got, err, want)
		}
	}
	for _, skill := range []skillfiles.Skill{
		{Name: "no-skill"}, {Name: "p:disk"}, {Name: ".."}, {Name: ""},
		{Name: "p:none", PluginFolder: plugin}, {Name: "p:", PluginFolder: plugin}, {Name: "p:plan", PluginFolder: "builtin"},
	} {
		if _, err := skillfiles.NewLibrary(own).Find(skill); !errors.Is(err, skillfiles.ErrNoFolder) {
			t.Errorf("Find(%+v) error = %v, want ErrNoFolder", skill, err)
		}
	}
}

func TestLookStaysInTheSkill(t *testing.T) {
	home := t.TempDir()
	own := filepath.Join(home, "skills")
	place(t, home, map[string]string{
		"private.txt": "p", "skills/other/SKILL.md": "x", "skills/disk-too/a.md": "x",
		"skills/disk/SKILL.md": "x", "skills/disk/a.md": "a", "skills/disk/.git/config": "token", "skills/disk/.env": "K=1",
		"skills/disk/key.txt": "-----BEGIN OPENSSH PRIVATE KEY-----\n", "skills/disk/raw.bin": "\x00\x01",
	})
	link(t, filepath.Join(home, "private.txt"), filepath.Join(own, "disk", "out.md"))
	link(t, "a.md", filepath.Join(own, "disk", "in.md"))
	folder := find(t, own, skillfiles.Skill{Name: "disk"})
	for path, want := range map[string]error{
		"a.md": nil, "./a.md": nil, "in.md": nil, filepath.Join(own, "disk", "a.md"): nil,
		"none.md": skillfiles.ErrNoFile, "out.md": skillfiles.ErrNoFile, "../other/SKILL.md": skillfiles.ErrNoFile,
		"../disk-too/a.md": skillfiles.ErrNoFile, "..": skillfiles.ErrNoFile, ".git/config": skillfiles.ErrNoFile,
		filepath.Join(home, "private.txt"): skillfiles.ErrNoFile, "/etc/hostname": skillfiles.ErrNoFile,
		".env": attachment.ErrSecret, "key.txt": attachment.ErrSecret, "raw.bin": attachment.ErrKind,
	} {
		if got, err := folder.Look(path, 0); !errors.Is(err, want) || (want != nil && got.Text != "") {
			t.Errorf("Look(%q) = %+v, %v, want %v", path, got, err, want)
		}
	}
}

func TestASkillOfAPluginReadsWhatThePluginShares(t *testing.T) {
	root := t.TempDir()
	place(t, root, map[string]string{
		"outside.md": "x", "plugin/CONNECTORS.md": "shared", "plugin/skills/plan/SKILL.md": "x",
	})
	folder := find(t, root, skillfiles.Skill{Name: "p:plan", PluginFolder: filepath.Join(root, "plugin")})
	if got, err := folder.Look("../../CONNECTORS.md", 0); err != nil || got.Text != "shared" {
		t.Errorf("Look() = %+v, %v", got, err)
	}
	if _, err := folder.Look("../../../outside.md", 0); !errors.Is(err, skillfiles.ErrNoFile) {
		t.Errorf("Look() outside the plugin: error = %v", err)
	}
}

func TestLookListsFolders(t *testing.T) {
	own := t.TempDir()
	files := map[string]string{"many/SKILL.md": "x", "disk/SKILL.md": "x", "disk/scripts/b.sh": "x", "disk/.git/config": "x"}
	for number := range skillfiles.MaxListed {
		files[fmt.Sprintf("many/%d.md", number)] = "x"
	}
	place(t, own, files)
	disk := find(t, own, skillfiles.Skill{Name: "disk"})
	for path, want := range map[string][]string{"": {"SKILL.md", "scripts/b.sh"}, "scripts": {"scripts/b.sh"}} {
		if got, err := disk.Look(path, 0); err != nil || !slices.Equal(got.Files, want) || got.IsCut {
			t.Errorf("Look(%q) = %+v, %v, want %q", path, got, err, want)
		}
	}
	if got, _ := find(t, own, skillfiles.Skill{Name: "many"}).Look("", 0); len(got.Files) != skillfiles.MaxListed || !got.IsCut {
		t.Errorf("%d files listed, cut: %v", len(got.Files), got.IsCut)
	}
}

func TestLookGivesALongTextInPages(t *testing.T) {
	own := t.TempDir()
	lines, oneLine := strings.Repeat("ação\n", 20_000), strings.Repeat("ç", 50_000)
	place(t, own, map[string]string{"s/SKILL.md": "x", "s/lines.md": lines, "s/one.md": oneLine})
	folder := find(t, own, skillfiles.Skill{Name: "s"})
	for name, want := range map[string]string{"lines.md": lines, "one.md": oneLine} {
		read := ""
		for next, isFirst := 0, true; isFirst || next > 0; isFirst = false {
			page, err := folder.Look(name, next)
			if err != nil || len(page.Text) > skillfiles.MaxPageBytes || strings.ToValidUTF8(page.Text, "") != page.Text {
				t.Fatalf("%s at %d: %d bytes, %v", name, next, len(page.Text), err)
			}
			read, next = read+page.Text, page.Next
		}
		if read != want {
			t.Errorf("%s: the pages are not the text", name)
		}
	}
	for _, offset := range []int{-1, 1 << 40} {
		if _, err := folder.Look("lines.md", offset); err != nil {
			t.Errorf("Look() at %d: %v", offset, err)
		}
	}
}
