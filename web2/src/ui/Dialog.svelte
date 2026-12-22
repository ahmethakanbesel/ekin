<script lang="ts">
  import { Dialog } from "bits-ui"
  import type { Snippet } from "svelte"
  import X from "@lucide/svelte/icons/x"
  import { m } from "@/i18n"

  /** A dialog in the middle of the screen, or with `side` a sheet at its right edge. */
  let {
    open = $bindable(false),
    title,
    description,
    children,
    footer,
    side = false,
    size = "md",
    onclose,
    hold = false,
  }: {
    open: boolean
    title: string
    description?: string
    children?: Snippet
    footer?: Snippet
    side?: boolean
    size?: "sm" | "md" | "lg" | "xl"
    onclose?: () => void
    /** Stays open: work inside would be lost. */
    hold?: boolean
  } = $props()
  const width = { sm: "26rem", md: "32rem", lg: "44rem", xl: "60rem" }
</script>

<Dialog.Root bind:open onOpenChange={(o) => { if (!o) onclose?.() }}>
  <Dialog.Portal>
    <Dialog.Overlay class="veil" />
    <Dialog.Content
      style="--w:{width[size]}"
      interactOutsideBehavior={hold ? "ignore" : "close"}
      class={["fixed z-[70] flex flex-col bg-raised shadow-float outline-none", side ? "sheet inset-y-0 right-0 w-[min(var(--w),100vw)] border-l border-line" : "float top-1/2 left-1/2 max-h-[min(88dvh,60rem)] w-[min(var(--w),100vw-1.5rem)] -translate-1/2 rounded-2xl!"]}
    >
      <header class="flex items-start gap-4 px-6 pt-5 pb-1">
        <div class="min-w-0 flex-1">
          <Dialog.Title class="text-lg leading-snug font-semibold">{title}</Dialog.Title>
          {#if description}<Dialog.Description class="mt-1 text-sm text-muted">{description}</Dialog.Description>{/if}
        </div>
        <Dialog.Close class="btn btn-bare btn-icon btn-sm -mr-2 text-muted" aria-label={m.common.close}><X /></Dialog.Close>
      </header>
      <div class="scroll min-h-0 flex-1 px-6 pt-4 pb-6">{@render children?.()}</div>
      {#if footer}<footer class="flex flex-wrap items-center justify-end gap-2 border-t border-line px-6 py-3.5">{@render footer()}</footer>{/if}
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>

<style>
  @media (prefers-reduced-motion: no-preference) {
    :global(.sheet[data-state="open"]) {
      animation: slide-in 0.46s var(--settle);
    }
    :global(.sheet[data-state="closed"]) {
      animation: slide-out 0.18s ease-in forwards;
    }
  }
</style>
