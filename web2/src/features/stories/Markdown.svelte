<script lang="ts" module>
  import DOMPurify from "dompurify"
  import { marked } from "marked"
  // Links in agent-written Markdown open in a new tab and pass no referrer.
  DOMPurify.addHook("afterSanitizeAttributes", (node) => {
    if (node.tagName === "A" && node.getAttribute("href")) {
      node.setAttribute("target", "_blank")
      node.setAttribute("rel", "noopener noreferrer")
    }
  })
</script>

<script lang="ts">
  let { source, lang, class: cls = "" }: { source: string; lang?: string; class?: string } = $props()
  const html = $derived(DOMPurify.sanitize(marked.parse(source, { async: false, gfm: true })))
</script>

<!-- Sanitised above. -->
<!-- eslint-disable-next-line svelte/no-at-html-tags -->
<div {lang} class={["prose break-words [&>:first-child]:mt-0 [&>:last-child]:mb-0", cls]}>{@html html}</div>
