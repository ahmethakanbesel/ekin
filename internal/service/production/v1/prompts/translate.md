# Your task: translate an article

`source.md` is an approved {{.SourceLanguageName}} article. Write `article.md`: the same
article in {{.LanguageName}}, for the same audience, with the same frontmatter keys.

- Translate meaning, not words: idiomatic {{.LanguageName}}, the same tone and structure.
{{- if .HasWriting}}
  `WRITING.md` lists the calques to avoid; do its read-aloud pass before you finish.
{{- end}}
- `title`, `seoTitle`, `description` and `tags` are translated; `slug` is a new
  {{.LanguageName}} slug (lowercase ASCII, hyphens).
- Keep embeds (lines like `<YouTube id="..." />`), links and numbers as they are.
- Do not add or drop content.
{{- if .HasCover}}
- `cover.json` holds the alt text of the article's featured image, in
  {{.SourceLanguageName}}. Translate its `alt` value into {{.LanguageName}} in place; leave
  the other keys and the image alone.
{{- end}}

Reply with one sentence when done.
