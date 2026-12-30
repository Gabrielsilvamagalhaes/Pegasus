// Package speechmodel keeps the models that turn speech into text: which ones there
// are, their download, and which one is in use. None comes with Pegasus.
//
//	library := speechmodel.NewLibrary(ctx, speechmodel.Catalog(), parts)
//	err := library.Download("whisper-large-v3-turbo-q5_0")
package speechmodel

import "crypto/sha256"

// ID names a model of the catalog.
//
//	const turbo speechmodel.ID = "whisper-large-v3-turbo-q5_0"
type ID string

// Model is a published file that whisper.cpp can read.
//
//	path := folder.Path(model)
type Model struct {
	ID   ID
	Name string
	// Version tells apart files of one model, such as how it was compressed.
	Version  string
	FileName string
	URL      string
	Size     int64
	Digest   [sha256.Size]byte
}

// Catalog returns the models that Pegasus offers, the recommended one first. Another
// one is an entry here, and nothing else.
//
//	for _, model := range speechmodel.Catalog() { offer(model) }
func Catalog() []Model {
	return []Model{{
		ID: "whisper-large-v3-turbo-q5_0", Name: "Whisper large-v3-turbo", Version: "q5_0",
		FileName: "ggml-large-v3-turbo-q5_0.bin",
		// A commit and not a branch, so that the file stays the one of the digest.
		URL:  "https://huggingface.co/ggerganov/whisper.cpp/resolve/5359861c739e955e79d9a303bcbc70fb988958b1/ggml-large-v3-turbo-q5_0.bin",
		Size: 574_041_195,
		Digest: [sha256.Size]byte{
			0x39, 0x42, 0x21, 0x70, 0x9c, 0xd5, 0xad, 0x1f, 0x40, 0xc4, 0x6e, 0x60, 0x31, 0xca, 0x61, 0xbc,
			0xe8, 0x89, 0x31, 0xe6, 0xe0, 0x88, 0xc1, 0x88, 0x29, 0x4c, 0x6d, 0x5a, 0x55, 0xff, 0xa7, 0xe2,
		},
	}}
}
