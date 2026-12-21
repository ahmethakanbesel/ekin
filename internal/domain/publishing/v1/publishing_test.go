package publishing_test

import (
	"testing"

	publishing "github.com/ahmethakanbesel/ekin/internal/domain/publishing/v1"
)

func TestBlogTargetPostURL(t *testing.T) {
	tests := []struct {
		name          string
		defaultLocale string
		locale        string
		want          string
	}{
		{"english by default", "", "en", "https://example.com/blog/how-sleep-works/"},
		{"other locale gets a prefix", "", "tr", "https://example.com/tr/blog/how-sleep-works/"},
		{"turkish default", "tr", "tr", "https://example.com/blog/how-sleep-works/"},
		{"english beside a turkish default", "tr", "en", "https://example.com/en/blog/how-sleep-works/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := publishing.BlogTarget{Kind: publishing.BlogDir, Dir: "/srv/site", ContentDir: "src/content/blog", SiteURL: "https://example.com/", DefaultLocale: tt.defaultLocale}
			if err := b.Validate(); err != nil {
				t.Fatal(err)
			}
			if got := b.PostURL(tt.locale, "how-sleep-works"); got != tt.want {
				t.Fatalf("PostURL = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBlogTargetPublishMode(t *testing.T) {
	github := func(mode publishing.PublishMode) publishing.BlogTarget {
		return publishing.BlogTarget{Kind: publishing.BlogGitHub, Repo: "o/site", ContentDir: "src/content/blog", SealedToken: "sealed", Mode: mode}
	}
	dir := func(mode publishing.PublishMode) publishing.BlogTarget {
		return publishing.BlogTarget{Kind: publishing.BlogDir, Dir: "/srv/site", ContentDir: "src/content/blog", Mode: mode}
	}
	tests := []struct {
		name     string
		target   publishing.BlogTarget
		wantMode publishing.PublishMode
		wantPRs  bool
		wantErr  bool
	}{
		{name: "github defaults to commits", target: github(""), wantMode: publishing.PublishCommit},
		{name: "github commits", target: github(publishing.PublishCommit), wantMode: publishing.PublishCommit},
		{name: "github pull requests", target: github(publishing.PublishPullRequest), wantMode: publishing.PublishPullRequest, wantPRs: true},
		{name: "unknown mode", target: github("push"), wantErr: true},
		{name: "a local checkout has no mode", target: dir(publishing.PublishCommit), wantMode: ""},
		{name: "a local checkout cannot open pull requests", target: dir(publishing.PublishPullRequest), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := tt.target
			err := b.Validate()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("accepted mode %q for %s", tt.target.Mode, tt.target.Kind)
				}
				return
			}
			if err != nil || b.Mode != tt.wantMode || b.PullRequests() != tt.wantPRs {
				t.Fatalf("validate = %v, mode %q, pull requests %v", err, b.Mode, b.PullRequests())
			}
		})
	}
}

func TestFeaturedImageValidate(t *testing.T) {
	ok := publishing.FeaturedImage{Field: "image", File: "public/blog/{slug}/cover.{ext}", Value: "/blog/{slug}/cover.{ext}"}
	with := func(edit func(*publishing.FeaturedImage)) publishing.FeaturedImage {
		f := ok
		edit(&f)
		return f
	}
	tests := []struct {
		name string
		img  publishing.FeaturedImage
		ok   bool
	}{
		{"minimal", ok, true},
		{"nested keys", with(func(f *publishing.FeaturedImage) {
			f.Field, f.AltField, f.CreditField = "cover.src", "cover.alt", "cover.credit"
		}), true},
		{"no field", with(func(f *publishing.FeaturedImage) { f.Field = "" }), false},
		{"field is not a key", with(func(f *publishing.FeaturedImage) { f.Field = "my image" }), false},
		{"alt reuses the field", with(func(f *publishing.FeaturedImage) { f.AltField = "image" }), false},
		{"no value", with(func(f *publishing.FeaturedImage) { f.Value = " " }), false},
		{"file without slug would collide", with(func(f *publishing.FeaturedImage) { f.File = "public/cover.{ext}" }), false},
		{"file without ext", with(func(f *publishing.FeaturedImage) { f.File = "public/{slug}/cover.jpg" }), false},
		{"file leaves the repo", with(func(f *publishing.FeaturedImage) { f.File = "../{slug}/cover.{ext}" }), false},
		{"absolute file", with(func(f *publishing.FeaturedImage) { f.File = "/public/{slug}/cover.{ext}" }), false},
		{"unknown placeholder in the file", with(func(f *publishing.FeaturedImage) { f.File = "public/{slug}/{name}.{ext}" }), false},
		{"unknown placeholder in the value", with(func(f *publishing.FeaturedImage) { f.Value = "/{year}/{slug}.{ext}" }), false},
		{"path and file are for the value", with(func(f *publishing.FeaturedImage) { f.Value = "{path}" }), true},
		{"path is not for the file", with(func(f *publishing.FeaturedImage) { f.File = "{path}/{slug}.{ext}" }), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := publishing.BlogTarget{Kind: publishing.BlogDir, Dir: "/srv/site", ContentDir: "src/content/blog", Image: &tt.img}
			if err := b.Validate(); (err == nil) != tt.ok {
				t.Fatalf("Validate = %v, want ok=%v", err, tt.ok)
			}
		})
	}
}

func TestFeaturedImagePlace(t *testing.T) {
	post := "marketing/src/content/blog/tr/how-sleep-works.md"
	tests := []struct {
		name            string
		img             publishing.FeaturedImage
		post            string
		ext             string
		wantFile, value string
		ok              bool
	}{
		{"public folder", publishing.FeaturedImage{Field: "image", File: "marketing/public/blog/{slug}/cover.{ext}", Value: "/blog/{slug}/cover.{ext}"}, post,
			"JPG", "marketing/public/blog/how-sleep-works/cover.jpg", "/blog/how-sleep-works/cover.jpg", true},
		{"beside the post", publishing.FeaturedImage{Field: "image", File: "marketing/src/content/blog/tr/{slug}-cover.{ext}", Value: "./{file}"}, post,
			".webp", "marketing/src/content/blog/tr/how-sleep-works-cover.webp", "./how-sleep-works-cover.webp", true},
		{"value from the path", publishing.FeaturedImage{Field: "image", File: "static/img/{slug}.{ext}", Value: "/{path}"}, "content/post.md",
			"png", "static/img/how-sleep-works.png", "/static/img/how-sleep-works.png", true},
		{"relative to the post", publishing.FeaturedImage{Field: "heroImage", File: "marketing/src/assets/blog/{slug}.{ext}", Value: "{rel}"}, post,
			"jpg", "marketing/src/assets/blog/how-sleep-works.jpg", "../../../assets/blog/how-sleep-works.jpg", true},
		{"relative from the repository root", publishing.FeaturedImage{Field: "image", File: "images/{slug}.{ext}", Value: "{rel}"}, "post.md",
			"jpg", "images/how-sleep-works.jpg", "./images/how-sleep-works.jpg", true},
		{"not an image", publishing.FeaturedImage{Field: "image", File: "p/{slug}.{ext}", Value: "{file}"}, post, "exe", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, value, ok := tt.img.Place(tt.post, "how-sleep-works", "tr", tt.ext)
			if ok != tt.ok || file != tt.wantFile || value != tt.value {
				t.Fatalf("Place = %q, %q, %v; want %q, %q, %v", file, value, ok, tt.wantFile, tt.value, tt.ok)
			}
		})
	}
}
