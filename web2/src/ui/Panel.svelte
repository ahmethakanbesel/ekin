<script lang="ts">
  import type { Snippet } from "svelte"
  /** One titled part of a settings-like page: what it is on the left, its controls on the right. */
  let { title, description, children, aside, wide = false, id }: { title: string; description?: string; children: Snippet; aside?: Snippet; wide?: boolean; id?: string } = $props()
</script>

<section {id} class="@container border-t border-line py-8 first:border-t-0 first:pt-0">
  <div class={["grid gap-x-10 gap-y-5", !wide && "@3xl:grid-cols-[17rem_minmax(0,1fr)]"]}>
    <header class={[wide && "flex flex-wrap items-end justify-between gap-4"]}>
      <div><h2 class="text-[1.0625rem]">{title}</h2>{#if description}<p class="mt-1 max-w-[42rem] text-sm text-muted">{description}</p>{/if}</div>
      {#if aside}<div class={["flex flex-wrap gap-2", !wide && "mt-4"]}>{@render aside()}</div>{/if}
    </header>
    <div class="min-w-0">{@render children()}</div>
  </div>
</section>
