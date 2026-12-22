<script lang="ts">
  import type { Snippet } from "svelte"
  /** Settings that belong together, under one heading. */
  let { title, children }: { title: string; children: Snippet } = $props()
  const id = $props.id()
</script>

<section aria-labelledby={id} class="@container [&+&]:mt-7">
  <h3 {id} class="pb-2 text-[0.9375rem]">{title}</h3>
  <div class="rows">{@render children()}</div>
</section>
