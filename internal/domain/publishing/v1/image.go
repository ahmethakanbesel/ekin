package publishing

import (
	"path"
	"regexp"
	"strings"

	"github.com/ahmethakanbesel/ekin/internal/apperror"
)

// FeaturedImage maps an article's featured image onto a blog's layout,
// so Ekin can serve blog software it knows nothing else about: which
// frontmatter field carries the image, where the file goes in the
// repository, and what the field says about it. A blog without one has
// no featured images.
//
// File and Value are templates over {slug}, {locale} and {ext} (the
// image's extension, without the dot). Value also knows {path}, the
// file's path in the repository, {file}, its name, and {rel}, its path
// relative to the post's folder (for blogs that import images by a
// relative path).
type FeaturedImage struct {
	// Field is the frontmatter key holding the image. A dotted key
	// ("cover.src") nests, for blogs whose image is an object.
	Field string `json:"field"`
	// AltField and CreditField are keys for the alt text and the photo
	// credit; empty leaves them out.
	AltField    string `json:"altField,omitempty"`
	CreditField string `json:"creditField,omitempty"`
	// File is where the image is committed, e.g.
	// "marketing/public/blog/{slug}/cover.{ext}".
	File string `json:"file"`
	// Value is what Field holds, e.g. "/blog/{slug}/cover.{ext}", or
	// "./cover.{ext}" for a blog that keeps images beside its posts.
	Value string `json:"value"`
}

var (
	fieldPattern       = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*(\.[A-Za-z_][A-Za-z0-9_-]*)*$`)
	placeholderPattern = regexp.MustCompile(`\{[^{}]*\}`)
	imageExtensions    = map[string]bool{"jpg": true, "jpeg": true, "png": true, "webp": true, "avif": true, "gif": true}
)

// ImageExtension reports whether ext (without the dot, any case) is an
// image format blogs take, and returns it normalised.
func ImageExtension(ext string) (string, bool) {
	ext = strings.ToLower(strings.TrimPrefix(ext, "."))
	return ext, imageExtensions[ext]
}

// validate checks f and cleans its file template.
func (f *FeaturedImage) validate() error {
	fail := func(m string) error { return apperror.New(apperror.ValidationFailed, "featured image: "+m) }
	if f.Field == "" {
		return fail("the frontmatter field is required")
	}
	seen := map[string]bool{}
	for _, k := range []struct{ label, key string }{{"field", f.Field}, {"alt field", f.AltField}, {"credit field", f.CreditField}} {
		if k.key == "" {
			continue
		}
		if !fieldPattern.MatchString(k.key) {
			return fail(k.label + " must be a frontmatter key such as image or cover.src")
		}
		if seen[k.key] {
			return fail("the fields must differ")
		}
		seen[k.key] = true
	}
	if strings.TrimSpace(f.File) == "" || strings.TrimSpace(f.Value) == "" {
		return fail("the file and value templates are required")
	}
	f.File = strings.TrimSpace(f.File)
	f.Value = strings.TrimSpace(f.Value)
	if !strings.Contains(f.File, "{slug}") {
		return fail("the file template must contain {slug}, or articles would overwrite each other's image")
	}
	if !strings.Contains(f.File, "{ext}") {
		return fail("the file template must contain {ext}")
	}
	if err := checkPlaceholders(f.File, "slug", "locale", "ext"); err != nil {
		return fail("the file template " + err.Error())
	}
	if err := checkPlaceholders(f.Value, "slug", "locale", "ext", "path", "file", "rel"); err != nil {
		return fail("the value template " + err.Error())
	}
	if path.IsAbs(f.File) || strings.Contains(f.File, "..") {
		return fail("the file must stay inside the repository")
	}
	return nil
}

func checkPlaceholders(tmpl string, known ...string) error {
	for _, p := range placeholderPattern.FindAllString(tmpl, -1) {
		name := p[1 : len(p)-1]
		ok := false
		for _, k := range known {
			ok = ok || k == name
		}
		if !ok {
			return &placeholderError{p}
		}
	}
	return nil
}

type placeholderError struct{ p string }

func (e *placeholderError) Error() string { return "has an unknown placeholder " + e.p }

// Place says where an article's image goes and what its field holds, for
// the post at repository path post and an image with extension ext. ok is
// false when ext is not an image format.
func (f FeaturedImage) Place(post, slug, locale, ext string) (file, value string, ok bool) {
	ext, ok = ImageExtension(ext)
	if !ok {
		return "", "", false
	}
	r := strings.NewReplacer("{slug}", slug, "{locale}", locale, "{ext}", ext)
	file = path.Clean(r.Replace(f.File))
	value = strings.NewReplacer("{path}", file, "{file}", path.Base(file), "{rel}", relative(path.Dir(post), file)).
		Replace(r.Replace(f.Value))
	return file, value, true
}

// relative is the path to file from directory dir, both in the
// repository, with "./" when file is below dir.
func relative(dir, file string) string {
	d, f := strings.Split(path.Clean(dir), "/"), strings.Split(path.Clean(file), "/")
	if dir == "." || dir == "" {
		d = nil
	}
	i := 0
	for i < len(d) && i < len(f)-1 && d[i] == f[i] {
		i++
	}
	up := strings.Repeat("../", len(d)-i)
	if up == "" {
		up = "./"
	}
	return up + strings.Join(f[i:], "/")
}
