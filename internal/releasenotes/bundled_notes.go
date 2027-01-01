package releasenotes

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"time"
)

//go:embed notes/*.md
var noteFiles embed.FS

// Bundle is the text of one version.
//
//	bundle := releasenotes.Bundle{Version: "0.10.0", Published: day, Changes: changes}
type Bundle struct {
	Version   string
	Published time.Time
	Changes   []Change
}

// Bundled returns the texts that are inside this Pegasus, in no order. It returns the
// good ones also with an error about the others.
//
//	bundles, err := releasenotes.Bundled()
func Bundled() ([]Bundle, error) { return readBundles(noteFiles) }

func readBundles(files fs.FS) ([]Bundle, error) {
	paths, err := fs.Glob(files, "notes/*.md")
	if err != nil {
		return nil, fmt.Errorf("list the release notes: %w", err)
	}
	var bundles []Bundle
	var failures []error
	for _, file := range paths {
		bundle, err := readBundle(files, file)
		if err != nil {
			failures = append(failures, fmt.Errorf("read the release notes %s: %w", file, err))
			continue
		}
		bundles = append(bundles, bundle)
	}
	return bundles, errors.Join(failures...)
}

// readBundle takes the day from a comment in the first line, which GitHub does not show.
func readBundle(files fs.FS, file string) (Bundle, error) {
	text, err := fs.ReadFile(files, file)
	if err != nil {
		return Bundle{}, err
	}
	first, rest, _ := strings.Cut(string(text), "\n")
	published, err := time.Parse("<!-- "+time.DateOnly+" -->", first)
	if err != nil {
		return Bundle{}, fmt.Errorf("invalid first line %.100q: expected <!-- 2026-12-31 -->", first)
	}
	changes, err := Parse(rest)
	if err != nil {
		return Bundle{}, err
	}
	return Bundle{Version: strings.TrimSuffix(path.Base(file), ".md"), Published: published, Changes: changes}, nil
}
