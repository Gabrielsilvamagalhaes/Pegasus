package host

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	"regexp"
	"strings"
)

// IconKind is where the icon of a host comes from.
//
//	icon := host.Icon{Kind: host.SymbolIcon, Name: "database", Tint: "teal"}
type IconKind string

// The kinds of icon.
const (
	// AutomaticIcon follows what the server runs.
	AutomaticIcon IconKind = "automatic"
	SystemIcon    IconKind = "system"
	SymbolIcon    IconKind = "symbol"
	ImageIcon     IconKind = "image"
)

const (
	pngPrefix = "data:image/png;base64,"
	// maxIconImage is far above a PNG of maxIconSide pixels that people choose.
	maxIconImage = 256 * 1024
	maxIconSide  = 128
)

// iconName is the shape of the names the interface has shapes and colors for. A name
// that it does not know shows as a server.
var iconName = regexp.MustCompile(`^[a-z0-9]{1,32}$`)

// ErrInvalidIcon means the icon cannot be saved.
var ErrInvalidIcon = errors.New("invalid host icon")

// Icon is what the user chose for a host.
//
//	icon := host.Icon{Kind: host.SystemIcon, Name: "debian"}
type Icon struct {
	Kind IconKind `json:"kind"`
	// Name is the system or the symbol.
	Name string `json:"name"`
	// Tint is the color of a symbol.
	Tint string `json:"tint"`
	// Image is a small PNG as a data URL. The interface draws whatever the user chose
	// into one, so nothing of an SVG file is ever kept.
	Image string `json:"image"`
}

// ShownIcon is the icon of a host and what its server runs.
//
//	for _, shown := range icons { draw(shown.HostID, shown.Icon, shown.System) }
type ShownIcon struct {
	HostID ID     `json:"hostId"`
	Icon   Icon   `json:"icon"`
	System System `json:"system"`
}

// Validate reports why the icon cannot be saved, as an *IconError.
//
//	err := host.Icon{Kind: "photo"}.Validate() // hosticons.invalid
func (i Icon) Validate() error {
	isNamed := iconName.MatchString(i.Name)
	switch {
	case i.Kind == AutomaticIcon, i.Kind == SystemIcon && isNamed:
		return nil
	case i.Kind == SymbolIcon && isNamed && iconName.MatchString(i.Tint):
		return nil
	case i.Kind == ImageIcon:
		return validImage(i.Image)
	}
	return &IconError{expected: "automatic, a system, a symbol with a tint, or an image", received: string(i.Kind) + " " + i.Name}
}

// normalized drops what the kind does not use.
func (i Icon) normalized() Icon {
	switch i.Kind {
	case SystemIcon:
		return Icon{Kind: i.Kind, Name: i.Name}
	case SymbolIcon:
		return Icon{Kind: i.Kind, Name: i.Name, Tint: i.Tint}
	case ImageIcon:
		return Icon{Kind: i.Kind, Image: i.Image}
	default:
		return Icon{Kind: i.Kind}
	}
}

func validImage(url string) error {
	refused := &IconError{
		expected: fmt.Sprintf("a PNG of at most %d by %d pixels", maxIconSide, maxIconSide),
		received: fmt.Sprintf("%d bytes", len(url)),
	}
	encoded, isPNG := strings.CutPrefix(url, pngPrefix)
	if !isPNG || len(encoded) > maxIconImage {
		return refused
	}
	content, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return refused
	}
	size, err := png.DecodeConfig(bytes.NewReader(content))
	if err != nil || size.Width > maxIconSide || size.Height > maxIconSide {
		return refused
	}
	return nil
}

// IconError is an Icon that cannot be saved.
//
//	var failure *host.IconError
//	if errors.As(err, &failure) { code := failure.FailureCode() }
type IconError struct{ expected, received string }

// Error names what was received and what was expected.
//
//	message := failure.Error()
func (e *IconError) Error() string {
	return fmt.Sprintf("%v: %q: expected %s", ErrInvalidIcon, e.received, e.expected)
}

// Unwrap returns ErrInvalidIcon.
//
//	errors.Is(failure, host.ErrInvalidIcon)
func (e *IconError) Unwrap() error { return ErrInvalidIcon }

// FailureCode returns "hosticons.invalid".
//
//	failure.FailureCode()
func (e *IconError) FailureCode() string { return "hosticons.invalid" }

// FailureParams returns nil: the text needs no value.
//
//	failure.FailureParams()
func (e *IconError) FailureParams() map[string]string { return nil }
