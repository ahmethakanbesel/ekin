<script lang="ts">
  import Up from "@lucide/svelte/icons/upload"
  import Alert from "@lucide/svelte/icons/circle-alert"
  import X from "@lucide/svelte/icons/x"
  import { slide } from "svelte/transition"
  import { m } from "@/i18n"
  import { formatBytes } from "@/lib/format"
  import { ms } from "@/lib/motion"
  import type { UploadItem } from "@/lib/upload-queue.svelte"
  /** Uploads in flight, waiting or failed, and the veil while files are dragged over the page. */
  let { queue, over = false, hint }: { queue: { items: UploadItem[]; cancel: (k: string) => void; dismiss: (k: string) => void }; over?: boolean; hint: string } = $props()
</script>

{#if over}
  <div class="pointer-events-none fixed inset-3 z-[60] grid place-items-center rounded-3xl border-2 border-dashed border-blue-ink bg-blue-soft/90"><p class="grid justify-items-center gap-3 text-lg font-medium [&_svg]:size-8!"><Up />{hint}</p></div>
{/if}
{#if queue.items.length}
  <section class="rows mb-6" aria-label={m.uploads.title}>
    {#each queue.items as it (it.key)}
      <div class="flex items-center gap-4 py-3" transition:slide={{ duration: ms(220) }}>
        {#if it.state === "failed"}<Alert class="text-red" />{:else}<Up class="text-muted" />{/if}
        <div class="min-w-0 flex-1">
          <p class="flex justify-between gap-4"><span class="truncate font-medium">{it.name}</span><span class="num shrink-0 text-sm text-muted">{formatBytes(it.size)}</span></p>
          {#if it.state === "failed"}<p class="text-sm text-red">{it.error}</p>
          {:else if it.state === "waiting"}<p class="text-sm text-muted">{m.uploads.waiting}</p>
          {:else}
            <div class="mt-1.5 flex items-center gap-3"><div class="h-1 flex-1 overflow-hidden rounded-full bg-fill" role="progressbar" aria-label={it.name} aria-valuenow={Math.round(it.progress * 100)}><div class="h-full origin-left rounded-full bg-blue transition-transform duration-200" style="transform:scaleX({it.progress})"></div></div><span class="num text-sm text-muted">{it.progress >= 1 ? m.uploads.processing : m.uploads.uploading(Math.round(it.progress * 100))}</span></div>
          {/if}
        </div>
        <button class="btn btn-bare btn-icon btn-sm" aria-label={it.state === "failed" ? m.uploads.dismiss : m.uploads.cancel} onclick={() => (it.state === "failed" ? queue.dismiss(it.key) : queue.cancel(it.key))}><X /></button>
      </div>
    {/each}
  </section>
{/if}
