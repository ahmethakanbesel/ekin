package production_test

import (
	"strings"
	"testing"

	production "github.com/ahmethakanbesel/ekin/internal/service/production/v1"
)

func TestAuditArticle(t *testing.T) {
	long := strings.Repeat("kelime ", 650)
	good := production.AuditInput{
		Title: "Ruminasyon nedir? Belirtileri", Description: "Ruminasyon nedir, nasıl fark edilir ve nasıl durdurulur: kısa ve açık bir rehber.",
		Body: "Ruminasyon nedir? Aynı düşünceyi tekrar tekrar çevirmektir. [WHO](https://www.who.int/x/) kaynaklıdır.\n\n## Belirtiler\n\nMetin. " +
			"Ayrıca [kaygı](/blog/kaygi) yazımıza bakın.",
		Keyword: "ruminasyon nedir", Own: "acme.com", Related: []string{"https://acme.com/blog/kaygi/"},
		Sources: "# Search results\n1. https://who.int/x?utm_source=feed\n",
	}
	tests := []struct {
		name string
		edit func(*production.AuditInput)
		want []string // substrings of findings, in order; none for a clean article
	}{
		{name: "a clean article", edit: func(*production.AuditInput) {}},
		{name: "a link in no source", edit: func(in *production.AuditInput) {
			in.Body += " Bkz. [çalışma](https://made-up.example/study/#r3) ve https://made-up.example/study."
		}, want: []string{"Links to made-up.example/study, which is in none of the sources"}},
		{name: "many unsourced links are capped", edit: func(in *production.AuditInput) {
			for _, h := range []string{"a", "b", "c", "d", "e", "f", "g"} {
				in.Body += " [x](https://" + h + ".example/)"
			}
		}, want: []string{"a.example", "b.example", "c.example", "d.example", "e.example", "…and 2 more links"}},
		{name: "the keyword is missing from the title and description", edit: func(in *production.AuditInput) {
			in.Title, in.Description = "Zihin döngüsü", "Aynı düşünceyi tekrar tekrar çevirmek üzerine kısa ve açık bir rehber, belirtileri ve yolları."
		}, want: []string{`"ruminasyon nedir" is missing from the title, the description`}},
		{name: "the keyword is missing from the opening", edit: func(in *production.AuditInput) {
			in.Body = strings.Repeat("giriş ", openingWordsForTest) + in.Body
		}, want: []string{"missing from the opening"}},
		{name: "an inflected keyword still counts", edit: func(in *production.AuditInput) { in.Title = "Ruminasyonun nedirini anlamak" }},
		{name: "no link to related pages", edit: func(in *production.AuditInput) {
			in.Body = strings.Replace(in.Body, "[kaygı](/blog/kaygi)", "kaygı", 1)
		}, want: []string{"Links to none of the site's pages on this topic (such as https://acme.com/blog/kaygi/)"}},
		{name: "an absolute link to a related page counts", edit: func(in *production.AuditInput) {
			in.Body = strings.Replace(in.Body, "(/blog/kaygi)", "(https://www.acme.com/blog/kaygi)", 1)
		}},
		{name: "no related pages, no demand", edit: func(in *production.AuditInput) {
			in.Related = nil
			in.Body = strings.Replace(in.Body, "[kaygı](/blog/kaygi)", "kaygı", 1)
		}},
		{name: "an image without alt text", edit: func(in *production.AuditInput) { in.Body += "\n\n![](/img/a.png) ![diagram](/img/b.png)" },
			want: []string{"1 image(s) have no alt text"}},
		{name: "a long article without subheadings", edit: func(in *production.AuditInput) {
			in.Body = "Ruminasyon nedir? " + long
			in.Related = nil
		}, want: []string{"no subheadings"}},
		{name: "within the length asked for", edit: func(in *production.AuditInput) { lengthCase(in, 800, 900) }},
		{name: "much shorter than asked", edit: func(in *production.AuditInput) { lengthCase(in, 650, 900) },
			want: []string{"The article is 650 words; the brief asked for about 900."}},
		{name: "much longer than asked", edit: func(in *production.AuditInput) { lengthCase(in, 1200, 900) },
			want: []string{"The article is 1200 words; the brief asked for about 900."}},
		{name: "no target, no length check", edit: func(in *production.AuditInput) { lengthCase(in, 300, 0) }},
		{name: "no keyword, no keyword checks", edit: func(in *production.AuditInput) { in.Keyword, in.Title = "", "Başka" }},
		{name: "mailto and anchors are not links to check", edit: func(in *production.AuditInput) {
			in.Body += " [yaz](mailto:a@b.com) [üst](#top) [ara](tel:123)"
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := good
			in.Related = append([]string(nil), good.Related...)
			tt.edit(&in)
			got := production.AuditArticle(in)
			if len(got) != len(tt.want) {
				t.Fatalf("findings %q, want %d matching %v", got, len(tt.want), tt.want)
			}
			for i, w := range tt.want {
				if !strings.Contains(got[i], w) {
					t.Fatalf("finding %d = %q, want it to contain %q", i, got[i], w)
				}
			}
		})
	}
}

const openingWordsForTest = 160

// lengthCase makes the body about n words, with a subheading so only length is in question.
func lengthCase(in *production.AuditInput, n, target int) {
	in.Body = "Ruminasyon nedir? Kısa bir giriş.\n\n## Başlık\n\n" + strings.Repeat("kelime ", n-6)
	in.Related, in.TargetWords = nil, target
}
