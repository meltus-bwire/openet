package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

// Brand is optional for snapshots written by earlier releases. Only the compact
// PNG produced by the dashboard is stored. No URLs, SVG or original uploads.
type Brand struct {
	Name    string `json:"name"`
	Color   string `json:"color"`
	Finish  string `json:"finish,omitempty"`
	Uniform bool   `json:"uniform,omitempty"`
	Logo    []byte `json:"logo,omitempty"`
}

func (b *Brand) validate() error {
	if b == nil {
		return nil
	}
	b.Name = strings.TrimSpace(b.Name)
	if !valid(b.Name, 42) || strings.ContainsAny(b.Name, "\n\r\t") {
		return errors.New("enter a company name of up to 42 characters")
	}
	if len(b.Color) != 7 || b.Color[0] != '#' {
		return errors.New("choose a theme color")
	}
	if _, err := hex.DecodeString(b.Color[1:]); err != nil {
		return errors.New("invalid theme color")
	}
	switch b.Finish {
	case "", "oak", "brand", "graphite":
	default:
		return errors.New("choose a wall finish")
	}
	if len(b.Logo) == 0 {
		return nil
	}
	if len(b.Logo) > 42000 {
		return errors.New("logo is too large")
	}
	config, err := png.DecodeConfig(bytes.NewReader(b.Logo))
	if err != nil || config.Width > 96 || config.Height > 96 {
		return errors.New("invalid logo size or format")
	}
	if _, err = png.Decode(bytes.NewReader(b.Logo)); err != nil {
		return errors.New("invalid logo")
	}
	return nil
}

// A new office revision supersedes earlier project overrides, including those
// in checkouts that are closed. Legacy project brands use the zero revision.
type officeBrand struct {
	Revision string `json:"revision"`
	Brand    *Brand `json:"brand"`
}

func (p *Project) loadOffice() error {
	b, err := os.ReadFile(filepath.Join(filepath.Dir(p.folder), "office.json"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var o officeBrand
	if err = json.Unmarshal(b, &o); err != nil {
		return err
	}
	if !keyPattern.MatchString(o.Revision) {
		return errors.New("invalid office revision")
	}
	if err = o.Brand.validate(); err != nil {
		return err
	}
	p.office = o
	return nil
}

func (p *Project) projectBrand() bool {
	return p.Brand != nil && p.BrandRevision == p.office.Revision
}
func (p *Project) activeBrand() *Brand {
	if p.projectBrand() {
		return p.Brand
	}
	return p.office.Brand
}

// Called with the workspace lock. One atomic write updates the whole office
// without rewriting any repository snapshots or changing individual outfits.
func (p *Project) setOffice(b *Brand) error {
	o := officeBrand{Revision: nonce(), Brand: b}
	if !p.demo {
		data, err := json.Marshal(o)
		if err != nil {
			return err
		}
		if err = saveFile(filepath.Dir(p.folder), "office.json", data); err != nil {
			return err
		}
	}
	for _, q := range p.all() {
		q.office = o
		q.brandID = nonce()
	}
	p.notify()
	return nil
}
