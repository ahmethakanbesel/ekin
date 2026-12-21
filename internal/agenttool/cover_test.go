package agenttool_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ahmethakanbesel/ekin/internal/agenttool"
	storydomain "github.com/ahmethakanbesel/ekin/internal/domain/story/v1"
)

// coverDir is a working dir with files, and the credits of the stock
// and library photos among them.
func coverDir(t *testing.T, credits []agenttool.Credit, files ...string) string {
	t.Helper()
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "assets"), 0o750)
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("img:"+f), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := json.Marshal(credits)
	_ = os.WriteFile(filepath.Join(dir, "assets", "credits.json"), b, 0o600)
	return dir
}

func TestCover(t *testing.T) {
	credits := []agenttool.Credit{
		{File: "assets/pexels-photo-7.jpg", Source: "Pexels", Kind: "photo", Author: "Ana"},
		{File: "assets/library-p1.png", Source: "Library", Kind: "photo", Author: "Ayşe", Licence: "CC BY"},
		{File: "assets/library-p2.webp", Source: "Library", Kind: "photo"},
		{File: "assets/pexels-video-9.webm", Source: "Pexels", Kind: "video"},
	}
	files := []string{"assets/pexels-photo-7.jpg", "assets/library-p1.png", "assets/library-p2.webp", "assets/pexels-video-9.webm", "assets/uncredited.jpg", "assets/notes.txt"}
	on := agenttool.Spec{Cover: true}
	tests := []struct {
		name       string
		spec       agenttool.Spec
		args       []string
		wantFile   string
		wantCredit string
		wantErr    string
	}{
		{"pexels photo", on, []string{"cover", "assets/pexels-photo-7.jpg", "--alt", "A woman  at a window"}, "cover.jpg", "Photo by Ana on Pexels", ""},
		{"library photo keeps its licence", on, []string{"cover", "assets/library-p1.png", "--alt", "Mountain"}, "cover.png", "Ayşe · CC BY", ""},
		{"library photo without credit", on, []string{"cover", "assets/library-p2.webp", "--alt", "Sea"}, "cover.webp", "", ""},
		{"flags before the file", on, []string{"cover", "--alt", "Sea", "assets/library-p2.webp"}, "cover.webp", "", ""},
		{"blog takes no image", agenttool.Spec{}, []string{"cover", "assets/pexels-photo-7.jpg", "--alt", "x"}, "", "", "takes no featured image"},
		{"alt text is required", on, []string{"cover", "assets/pexels-photo-7.jpg"}, "", "", "--alt is required"},
		{"a video is not a cover", on, []string{"cover", "assets/pexels-video-9.webm", "--alt", "x"}, "", "", "not an image a blog takes"},
		{"not from stock or the library", on, []string{"cover", "assets/uncredited.jpg", "--alt", "x"}, "", "", "has no credit"},
		{"outside assets", on, []string{"cover", "../elsewhere.jpg", "--alt", "x"}, "", "", "must be a photo in assets/"},
		{"not an image", on, []string{"cover", "assets/notes.txt", "--alt", "x"}, "", "", "not an image"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := coverDir(t, credits, files...)
			_, err := run(t, agenttool.Env{Dir: dir, Spec: tt.spec}, tt.args...)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want %q", err, tt.wantErr)
				}
				if _, ok := agenttool.CoverFile(dir); ok {
					t.Fatal("a refused cover was written")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got, ok := agenttool.CoverFile(dir); !ok || got != tt.wantFile {
				t.Fatalf("cover file = %q, %v; want %q", got, ok, tt.wantFile)
			}
			var meta storydomain.CoverMeta
			raw, _ := os.ReadFile(filepath.Join(dir, storydomain.ArtifactCoverMeta))
			if err := json.Unmarshal(raw, &meta); err != nil || meta.Credit != tt.wantCredit || meta.Alt == "" || strings.Contains(meta.Alt, "  ") {
				t.Fatalf("cover.json = %s (%v), want credit %q", raw, err, tt.wantCredit)
			}
		})
	}
}

func TestCoverReplacesTheEarlierOne(t *testing.T) {
	credits := []agenttool.Credit{{File: "assets/a.jpg", Source: "Pexels", Kind: "photo"}, {File: "assets/b.png", Source: "Pexels", Kind: "photo"}}
	dir := coverDir(t, credits, "assets/a.jpg", "assets/b.png")
	e := agenttool.Env{Dir: dir, Spec: agenttool.Spec{Cover: true}}
	for _, f := range []string{"assets/a.jpg", "assets/b.png"} {
		if _, err := run(t, e, "cover", f, "--alt", "x"); err != nil {
			t.Fatal(err)
		}
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "cover.*")); len(m) != 2 { // cover.png and cover.json
		t.Fatalf("cover files = %v", m)
	}
	if got, _ := agenttool.CoverFile(dir); got != "cover.png" {
		t.Fatalf("cover = %q, want the later one", got)
	}
}
