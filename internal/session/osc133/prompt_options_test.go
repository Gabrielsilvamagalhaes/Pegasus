package osc133_test

import (
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/osc133"
)

// promptMarker is a PromptStart with its ID last, as the integration prints it.
func promptMarker(options string) string { return "\x1b]133;A;1;" + options + ";aid=k\x07" }

func TestParseReadsWhatAPromptSaysAboutTheLineBeforeIt(t *testing.T) {
	longest := "/" + strings.Repeat("%C3%A9", 511) + "a"
	cases := map[string]struct {
		options     string
		exitCode    int
		hasExitCode bool
		directory   string
	}{
		"both":                   {"exit=3;dir=/srv/app", 3, true, "/srv/app"},
		"neither":                {"x", 0, false, ""},
		"exit code 0":            {"exit=0;dir=/", 0, true, "/"},
		"negative, as in zsh":    {"exit=-1;dir=/", -1, true, "/"},
		"no number":              {"exit=;dir=/", 0, false, "/"},
		"exit code out of range": {"exit=99999999999;dir=/", 0, false, "/"},
		"unknown directory":      {"exit=1;dir=", 1, true, ""},
		"every kind of byte":     {"dir=/a%20b%1B%5D133%3BA%07%0A%3B%25%C3%A9%FF", 0, false, "/a b\x1b]133;A\a\n;%é\xff"},
		"an encoded option":      {"dir=/a%3Baid%3Dguess", 0, false, "/a;aid=guess"},
		"lower case digits":      {"dir=/%c3%a9", 0, false, "/é"},
		"half a byte":            {"dir=/a%C", 0, false, ""},
		"no hexadecimal digits":  {"dir=/a%GGb", 0, false, ""},
		"the longest directory":  {"exit=0;dir=" + longest, 0, true, "/" + strings.Repeat("é", 511) + "a"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			stream := promptMarker(tc.options)
			for cut := range stream {
				marker := onlyMarker(t, stream[:cut], stream[cut:])
				if marker.Kind != osc133.PromptStart || marker.Number != 1 || marker.ID != "k" {
					t.Fatalf("marker = %+v, want a clean prompt of k", marker)
				}
				if marker.ExitCode != tc.exitCode || marker.HasExitCode != tc.hasExitCode || marker.Directory != tc.directory {
					t.Fatalf("marker = %+v, want exit code %d (%v) in %q", marker, tc.exitCode, tc.hasExitCode, tc.directory)
				}
			}
		})
	}
}

func onlyMarker(t *testing.T, chunks ...string) osc133.Marker {
	t.Helper()
	parser, markers := &osc133.Parser{}, []osc133.Marker{}
	for _, chunk := range chunks {
		for _, piece := range parser.Parse([]byte(chunk)) {
			if piece.Marker == nil {
				t.Fatalf("output %q, want nothing but a marker", piece.Raw)
			}
			markers = append(markers, *piece.Marker)
		}
	}
	if len(markers) != 1 {
		t.Fatalf("markers = %+v, want one", markers)
	}
	return markers[0]
}

// Only a prompt names a directory, so only that one may be long.
func TestASequenceThatNeverEndsIsOutputOnceItIsTooLong(t *testing.T) {
	for name, tc := range map[string]struct {
		start string
		limit int
	}{
		"prompt":  {"\x1b]133;A;1;", 4096},
		"command": {"\x1b]133;D;0;", 256},
	} {
		t.Run(name, func(t *testing.T) {
			parser := &osc133.Parser{}
			if pieces := parser.Parse([]byte(tc.start + strings.Repeat("x", tc.limit-10))); len(pieces) != 0 {
				t.Errorf("pieces = %d, want all of it held back", len(pieces))
			}
			if pieces := parser.Parse([]byte(strings.Repeat("x", 20))); len(pieces) != 1 {
				t.Errorf("pieces = %d, want the sequence as output", len(pieces))
			}
		})
	}
}
