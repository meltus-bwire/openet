package app

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/meltus-bwire/openet"
)

var localAsset = regexp.MustCompile(`(?:src|href)="/([^"#?]+)"`)

func TestEveryAssetThePageLoadsIsEmbedded(test *testing.T) {
	page, err := fs.ReadFile(openet.Web, "web/index.html")
	if err != nil {
		test.Fatal(err)
	}
	found := localAsset.FindAllStringSubmatch(string(page), -1)
	if len(found) == 0 {
		test.Fatal("no local assets found in the page: the pattern no longer matches")
	}
	for _, match := range found {
		if _, err := fs.Stat(openet.Web, "web/"+match[1]); err != nil {
			test.Errorf("the page loads /%s but it is not embedded: %v", match[1], err)
		}
	}
}

func TestEmbeddedAssetsSurviveModulePackaging(test *testing.T) {
	err := fs.WalkDir(openet.Web, "web", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(path, "vendor/") || strings.Contains(path, "/vendor/") {
			test.Errorf("%s: Go leaves folders named vendor out of a published module, so go install builds would lack this file. Rename the folder", path)
		}
		return nil
	})
	if err != nil {
		test.Fatal(err)
	}
}
