package monitoring

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// notStorage are types that keep nothing on a disk, or are a read-only image such as a snap.
var notStorage = map[string]bool{
	"tmpfs": true, "devtmpfs": true, "ramfs": true, "efivarfs": true, "overlay": true,
	"squashfs": true, "iso9660": true, "fuse.snapfuse": true, "fuse.lxcfs": true,
}

// storageOf returns the filesystems by where they are, or what the server said instead.
func storageOf(section string) (filesystems []Filesystem, failure string) {
	filesystems = []Filesystem{}
	hasType, said := false, ""
	for line := range strings.Lines(section) {
		line = strings.TrimSpace(line)
		filesystem, isRow := filesystemOf(line, hasType)
		switch {
		case strings.HasPrefix(line, "Filesystem "):
			hasType = strings.Contains(line, " Type ")
		case !isRow:
			said = cmp.Or(said, line)
		case isStorage(filesystem):
			filesystems = append(filesystems, filesystem)
		}
	}
	if len(filesystems) == 0 {
		return filesystems, cmp.Or(said, "df")
	}
	slices.SortFunc(filesystems, byPlace)
	return filesystems, ""
}

func byPlace(a, b Filesystem) int { return strings.Compare(a.MountedOn, b.MountedOn) }

// filesystemOf reads "device [type] size used free share% place", where the place may
// have spaces.
func filesystemOf(line string, hasType bool) (Filesystem, bool) {
	fields := strings.Fields(line)
	if !hasType && len(fields) > 0 {
		fields = slices.Insert(fields, 1, "")
	}
	if len(fields) < 7 {
		return Filesystem{}, false
	}
	var sizes [3]int64
	for index := range sizes {
		kilobytes, err := strconv.ParseInt(fields[2+index], 10, 64)
		if err != nil {
			return Filesystem{}, false
		}
		sizes[index] = kilobytes * bytesPerKilobyte
	}
	return Filesystem{
		Device: fields[0], Type: fields[1], Size: sizes[0], Used: sizes[1], Free: sizes[2],
		MountedOn: strings.Join(fields[6:], " "),
	}, true
}

// isStorage keeps / whatever it is on, as in a container.
func isStorage(filesystem Filesystem) bool {
	if filesystem.Size == 0 {
		return false
	}
	isPseudo := notStorage[filesystem.Type] || (filesystem.Type == "" && !strings.HasPrefix(filesystem.Device, "/"))
	return filesystem.MountedOn == "/" || !isPseudo
}
