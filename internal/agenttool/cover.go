package agenttool

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	publishingdomain "github.com/ahmethakanbesel/ekin/internal/domain/publishing/v1"
	storydomain "github.com/ahmethakanbesel/ekin/internal/domain/story/v1"
)

// cover makes file, a photo already in assets/ (from stock or the
// library), the article's featured image: it is copied to cover.<ext>
// with its alt text and credit in cover.json, replacing any earlier one.
func (e Env) cover(file, alt string) error {
	if !e.Spec.Cover {
		return errors.New("this article takes no featured image")
	}
	alt = strings.Join(strings.Fields(alt), " ")
	if alt == "" {
		return errors.New("--alt is required: one sentence saying what the picture shows, in the article's language")
	}
	if file == "" {
		return errors.New("usage: ekin tool cover <file in assets/> --alt \"what it shows\"")
	}
	rel, err := filepath.Rel(e.Dir, e.path(file))
	if err != nil || !strings.HasPrefix(filepath.ToSlash(rel), "assets/") {
		return errors.New("the image must be a photo in assets/: fetch one with ekin tool stock --type photo or ekin tool library use <id>")
	}
	rel = filepath.ToSlash(rel)
	ext, ok := publishingdomain.ImageExtension(filepath.Ext(rel))
	if !ok {
		return fmt.Errorf("%s is not an image a blog takes (jpg, png, webp, avif or gif)", rel)
	}
	credits := readCredits(e.path("assets/credits.json"))
	i := slices.IndexFunc(credits, func(c Credit) bool { return c.File == rel })
	if i < 0 {
		return fmt.Errorf("%s has no credit: fetch the photo with ekin tool stock or ekin tool library use, not by hand", rel)
	}
	if k := credits[i].Kind; k != "" && k != "photo" {
		return fmt.Errorf("%s is a %s; a featured image is a photo", rel, k)
	}
	src, err := os.Open(e.path(rel)) //nolint:gosec // the agent's working directory
	if err != nil {
		return err
	}
	defer func() { _ = src.Close() }()
	// Whatever the agent chose before goes: there is one cover.
	for _, old := range coverFiles(e.Dir) {
		_ = os.Remove(old)
	}
	dest := e.path("cover." + ext)
	out, err := os.Create(dest) //nolint:gosec // the agent's working directory
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, src); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	meta, _ := json.MarshalIndent(storydomain.CoverMeta{Alt: alt, Credit: coverCredit(credits[i])}, "", "  ")
	if err := os.WriteFile(e.path(storydomain.ArtifactCoverMeta), meta, 0o600); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(e.Stdout, "cover.%s is the featured image (%s)\n", ext, rel)
	return nil
}

// coverFiles are the cover images in dir.
func coverFiles(dir string) []string {
	var out []string
	matches, _ := filepath.Glob(filepath.Join(dir, "cover.*"))
	for _, m := range matches {
		if _, ok := publishingdomain.ImageExtension(filepath.Ext(m)); ok {
			out = append(out, m)
		}
	}
	return out
}

// CoverFile is the article's featured image in dir, relative to it, and
// whether it has one.
func CoverFile(dir string) (string, bool) {
	files := coverFiles(dir)
	if len(files) == 0 {
		return "", false
	}
	return filepath.Base(files[0]), true
}

// coverCredit is how a photo is credited where a blog shows it.
func coverCredit(c Credit) string {
	switch {
	case c.Source == "Pexels" && c.Author != "":
		return "Photo by " + c.Author + " on Pexels"
	case c.Source == "Pexels":
		return "Photo from Pexels"
	}
	parts := []string{}
	for _, s := range []string{c.Author, c.Licence} {
		if s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, " · ")
}
