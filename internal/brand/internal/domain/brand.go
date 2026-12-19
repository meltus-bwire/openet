package domain

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"image/png"
	"strings"

	"github.com/meltus-bwire/openet/internal/shared"
)

const (
	maximumNameCharacters = 42
	colorPrefix           = '#'
	colorLength           = len("#rrggbb")
	maximumLogoBytes      = 42000
	maximumLogoPixels     = 96
	finishOak             = "oak"
	finishBrand           = "brand"
	finishGraphite        = "graphite"
)

var errNameTooLong = fmt.Errorf("enter a company name of up to %d characters", maximumNameCharacters)

type Brand struct {
	Name    string `json:"name"`
	Color   string `json:"color"`
	Finish  string `json:"finish,omitempty"`
	Uniform bool   `json:"uniform,omitempty"`
	Logo    []byte `json:"logo,omitempty"`
}

// Validate trims the name and checks the name, colour, wall finish and logo of the brand.
// @returns an error describing the first invalid field, or nil when the brand is valid or
// nil.
func (brand *Brand) Validate() error {
	if brand == nil {
		return nil
	}
	brand.Name = strings.TrimSpace(brand.Name)
	if !shared.Valid(brand.Name, maximumNameCharacters) || strings.ContainsAny(brand.Name, "\n\r\t") {
		return errNameTooLong
	}
	if len(brand.Color) != colorLength || brand.Color[0] != colorPrefix {
		return errors.New("choose a theme color")
	}
	if _, err := hex.DecodeString(brand.Color[1:]); err != nil {
		return errors.New("invalid theme color")
	}
	switch brand.Finish {
	case "", finishOak, finishBrand, finishGraphite:
	default:
		return errors.New("choose a wall finish")
	}
	if len(brand.Logo) == 0 {
		return nil
	}
	if len(brand.Logo) > maximumLogoBytes {
		return errors.New("logo is too large")
	}
	config, err := png.DecodeConfig(bytes.NewReader(brand.Logo))
	if err != nil || config.Width > maximumLogoPixels || config.Height > maximumLogoPixels {
		return errors.New("invalid logo size or format")
	}
	if _, err = png.Decode(bytes.NewReader(brand.Logo)); err != nil {
		return errors.New("invalid logo")
	}
	return nil
}

type OfficeBrand struct {
	Revision string `json:"revision"`
	Brand    *Brand `json:"brand"`
}
