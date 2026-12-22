<script lang="ts">
  let { tags, label, lang }: { tags: string[]; label: string; lang: string } = $props()
</script>

<ul aria-label={label} class="flex flex-wrap gap-1.5">{#each tags as t, i (i)}<li class="badge bg-fill" {lang}>{t}</li>{/each}</ul>
