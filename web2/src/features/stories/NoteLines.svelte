<script lang="ts">
  import type { Deliverable, Feedback } from "@/api/client"
  import { formatTimestamp, scopeLabel } from "./model"
  /** The notes of one change request, in reading order. */
  let { feedback, kind, lang }: { feedback: Feedback; kind: Deliverable["kind"]; lang: string } = $props()
</script>

<ul class="grid gap-1.5">{#each feedback.notes as n, i (i)}<li><span class="text-xs text-muted">{scopeLabel(n.scope, kind)}{n.atSeconds !== undefined ? ` · ${formatTimestamp(n.atSeconds)}` : ""}</span><p {lang}>“{n.text}”</p></li>{/each}</ul>
