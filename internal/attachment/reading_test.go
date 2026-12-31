package attachment_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
)

const (
	png  = "\x89PNG\r\n\x1a\n"
	key  = "-----BEGIN OPENSSH PRIVATE KEY-----\nabc\n"
	webp = "RIFF\x00\x00\x00\x00WEBPVP8 "
)

func TestFromBytesTellsTheKindByTheContent(t *testing.T) {
	tests := map[string]struct {
		name, data string
		kind       attachment.Kind
		mediaType  string
		text       string
	}{
		"png":                {"Pasted image", png, attachment.KindImage, "image/png", ""},
		"jpeg under a lie":   {"photo.txt", "\xff\xd8\xff\xe0", attachment.KindImage, "image/jpeg", ""},
		"webp":               {"a.webp", webp, attachment.KindImage, "image/webp", ""},
		"gif":                {"a.gif", "GIF89a", attachment.KindImage, "image/gif", ""},
		"pdf":                {"a.pdf", "%PDF-1.7\n", attachment.KindPDF, "application/pdf", ""},
		"log with colors":    {"app.log", "\x1b[31mfailed\x1b[0m\n", attachment.KindText, "text/plain", "\x1b[31mfailed\x1b[0m\n"},
		"svg":                {"a.svg", "<svg/>", attachment.KindText, "text/plain", "<svg/>"},
		"text with a mark":   {"a.txt", "\xef\xbb\xbfolá", attachment.KindText, "text/plain", "olá"},
		"latin-1":            {"a.txt", "ol\xe1", attachment.KindText, "text/plain", "olá"},
		"utf-16 of Windows":  {"a.txt", "\xff\xfeo\x00l\x00\xe1\x00", attachment.KindText, "text/plain", "olá"},
		"utf-16, big endian": {"a.txt", "\xfe\xff\x00o\x00l\x00\xe1", attachment.KindText, "text/plain", "olá"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := attachment.FromBytes(test.name, []byte(test.data))
			if err != nil || got.Kind != test.kind || got.MediaType != test.mediaType {
				t.Fatalf("FromBytes() = %q %q, %v; want %q %q", got.Kind, got.MediaType, err, test.kind, test.mediaType)
			}
			if got.ID == "" || got.Name != test.name || got.Size != int64(len(test.data)) {
				t.Errorf("file = %+v", got.File)
			}
			if test.text != "" && string(got.Data) != test.text {
				t.Errorf("text = %q, want %q", got.Data, test.text)
			}
		})
	}
}

func TestFromBytesRefuses(t *testing.T) {
	tests := map[string]struct {
		name, data string
		want       error
	}{
		"a key by name":           {"id_ed25519", "x", attachment.ErrSecret},
		"a key by content":        {"notes.txt", "my key:\n" + key, attachment.ErrSecret},
		"a key of PGP":            {"a.txt", "-----BEGIN PGP PRIVATE KEY BLOCK-----", attachment.ErrSecret},
		"a key of PuTTY":          {"a.txt", "PuTTY-User-Key-File-3: ssh-ed25519", attachment.ErrSecret},
		"a key in UTF-16":         {"a.txt", "\xff\xfe" + strings.Join(strings.Split(key, ""), "\x00") + "\x00", attachment.ErrSecret},
		"an environment file":     {".env", "A=1", attachment.ErrSecret},
		"one of an environment":   {".env.production", "A=1", attachment.ErrSecret},
		"a program":               {"ls", "\x7fELF\x02\x01\x01\x00", attachment.ErrKind},
		"an empty file":           {"a.txt", "", attachment.ErrEmpty},
		"too much text":           {"a.log", strings.Repeat("a", attachment.MaxTextBytes+1), attachment.ErrTextTooLarge},
		"an image that is larger": {"a.png", png + strings.Repeat("a", attachment.MaxBytes), attachment.ErrTooLarge},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := attachment.FromBytes(test.name, []byte(test.data))
			if !errors.Is(err, test.want) {
				t.Errorf("FromBytes() error = %v, want %v", err, test.want)
			}
		})
	}
}

func write(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadKeepsThePathAndTheContentAsItWas(t *testing.T) {
	path := write(t, "disk.png", []byte(png))
	got, err := attachment.Read(path)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got.Name != "disk.png" || got.Path != path || string(got.Data) != png {
		t.Errorf("Read() = %+v", got)
	}
}

func TestReadTellsTheWholeSizeOfWhatIsTooLarge(t *testing.T) {
	const size = attachment.MaxBytes + 1000
	path := write(t, "app.log", bytes.Repeat([]byte("é"), size/2))
	_, err := attachment.Read(path)
	tooLarge, isSize := errors.AsType[*attachment.SizeError](err)
	if !isSize || tooLarge.Size != size || !errors.Is(err, attachment.ErrTextTooLarge) {
		t.Errorf("Read() error = %v, want the size %d", err, size)
	}
}

func TestReadRefusesALinkToAKey(t *testing.T) {
	link := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.Symlink(write(t, "id_rsa", []byte("x")), link); err != nil {
		t.Fatal(err)
	}
	if _, err := attachment.Read(link); !errors.Is(err, attachment.ErrSecret) {
		t.Errorf("Read() error = %v, want a secret", err)
	}
}

func TestReadRefusesWhatIsNoPlainFile(t *testing.T) {
	pipe := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{pipe, t.TempDir(), "/nowhere/a.txt"} {
		if _, err := attachment.Read(path); !errors.Is(err, attachment.ErrUnusable) {
			t.Errorf("Read(%q) error = %v, want unusable", path, err)
		}
	}
}
