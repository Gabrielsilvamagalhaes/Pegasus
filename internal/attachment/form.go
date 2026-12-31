package attachment

import (
	"bytes"
	"encoding/binary"
	"net/http"
	"slices"
	"unicode/utf16"
	"unicode/utf8"
)

// form is what the content of a file is, whatever its name says.
type form struct {
	kind      Kind
	mediaType string
}

var (
	textForm    = form{KindText, "text/plain"}
	pdfForm     = form{KindPDF, "application/pdf"}
	imageTypes  = []string{"image/png", "image/jpeg", "image/webp", "image/gif"}
	pdfMark     = []byte("%PDF-")
	utf8Mark    = []byte("\xef\xbb\xbf")
	littleMark  = []byte("\xff\xfe")
	bigMark     = []byte("\xfe\xff")
	textControl = []byte("\t\n\v\f\r\b\x1b")
)

// binaryFormOf recognizes an image or a PDF by how it begins.
func binaryFormOf(data []byte) (form, bool) {
	if bytes.HasPrefix(data, pdfMark) {
		return pdfForm, true
	}
	mediaType := http.DetectContentType(data)
	return form{KindImage, mediaType}, slices.Contains(imageTypes, mediaType)
}

// readableText returns data as UTF-8. It reports false when data is no text.
func readableText(data []byte) ([]byte, bool) {
	switch {
	case bytes.HasPrefix(data, littleMark):
		return fromUTF16(data[2:], binary.LittleEndian), true
	case bytes.HasPrefix(data, bigMark):
		return fromUTF16(data[2:], binary.BigEndian), true
	case slices.ContainsFunc(data, isBinaryControl):
		return nil, false
	case utf8.Valid(data):
		return bytes.TrimPrefix(data, utf8Mark), true
	default:
		return fromLatin1(data), true
	}
}

// isBinaryControl tells the bytes no text has in any encoding of one byte. The colors of
// a terminal begin with an escape, which logs do have.
func isBinaryControl(char byte) bool { return char < ' ' && !bytes.Contains(textControl, []byte{char}) }

func fromUTF16(data []byte, order binary.ByteOrder) []byte {
	units := make([]uint16, 0, len(data)/2)
	for ; len(data) >= 2; data = data[2:] {
		units = append(units, order.Uint16(data))
	}
	return []byte(string(utf16.Decode(units)))
}

// fromLatin1 takes text that is not UTF-8 for the encoding of older files in the West.
func fromLatin1(data []byte) []byte {
	letters := make([]rune, len(data))
	for index, char := range data {
		letters[index] = rune(char)
	}
	return []byte(string(letters))
}
