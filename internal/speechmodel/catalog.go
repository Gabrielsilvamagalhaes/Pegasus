// Package speechmodel keeps the models that turn speech into text: which ones there
// are, their download, and which one is in use. None comes with Pegasus.
//
//	library := speechmodel.NewLibrary(ctx, speechmodel.Catalog(), parts)
//	err := library.Download("whisper-large-v3-turbo-q5_0")
package speechmodel

import (
	"crypto/sha256"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/dictation"
)

// ID names a model of the catalog.
//
//	const turbo speechmodel.ID = "whisper-large-v3-turbo-q5_0"
type ID string

// Model is a published file and the engine that can read it.
//
//	path := folder.Path(model)
type Model struct {
	ID   ID
	Name string
	// Engine is what runs it.
	Engine dictation.EngineName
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
		ID: "whisper-large-v3-turbo-q5_0", Name: "Whisper large-v3-turbo", Version: "q5_0", Engine: dictation.WhisperCpp,
		FileName: "ggml-large-v3-turbo-q5_0.bin",
		// A commit and not a branch, so that the file stays the one of the digest.
		URL:  "https://huggingface.co/ggerganov/whisper.cpp/resolve/5359861c739e955e79d9a303bcbc70fb988958b1/ggml-large-v3-turbo-q5_0.bin",
		Size: 574_041_195,
		Digest: [sha256.Size]byte{
			0x39, 0x42, 0x21, 0x70, 0x9c, 0xd5, 0xad, 0x1f, 0x40, 0xc4, 0x6e, 0x60, 0x31, 0xca, 0x61, 0xbc,
			0xe8, 0x89, 0x31, 0xe6, 0xe0, 0x88, 0xc1, 0x88, 0x29, 0x4c, 0x6d, 0x5a, 0x55, 0xff, 0xa7, 0xe2,
		},
	}, {
		ID: "cohere-transcribe-2.0-nano-q8_0", Name: "Cohere Transcribe 2.0 nano", Version: "Q8_0", Engine: dictation.TranscribeCpp,
		FileName: "cohere-transcribe-2.0-nano-Q8_0.gguf",
		URL: "https://huggingface.co/handy-computer/cohere-transcribe-2.0-nano-gguf/resolve/" +
			"e964315c3683c5c767418452ccce0819f455ac11/cohere-transcribe-2.0-nano-Q8_0.gguf",
		Size: 527_797_280,
		Digest: [sha256.Size]byte{
			0x2a, 0xfb, 0x16, 0xbc, 0xe0, 0x3e, 0x75, 0xf2, 0xc2, 0x5a, 0xef, 0xc3, 0xdb, 0xc0, 0xea, 0xba,
			0x87, 0x34, 0xa9, 0x8a, 0x6d, 0xdb, 0x3b, 0xba, 0x50, 0x14, 0x7d, 0x6b, 0x6f, 0xcb, 0xcd, 0x89,
		},
	}}
}
