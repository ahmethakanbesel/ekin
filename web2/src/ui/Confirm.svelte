<script lang="ts">
  import { AlertDialog } from "bits-ui"
  import type { Snippet } from "svelte"
  import { m } from "@/i18n"

  /** Asks before something that cannot be taken back. Stays open while `run` works; a false result keeps it open. */
  let {
    open = $bindable(false),
    title,
    body,
    action,
    danger = true,
    run,
    onclose,
    children,
    disabled = false,
    cancel = m.common.cancel,
  }: {
    open: boolean
    title: string
    body?: string
    action: string
    danger?: boolean
    run: () => unknown
    onclose?: () => void
    children?: Snippet
    disabled?: boolean
    cancel?: string
  } = $props()
  let busy = $state(false)
  async function go() {
    if (busy) return
    busy = true
    try {
      if ((await run()) !== false) {
        open = false
        onclose?.()
      }
    } finally {
      busy = false
    }
  }
</script>

<AlertDialog.Root bind:open onOpenChange={(o) => { if (!o) onclose?.() }}>
  <AlertDialog.Portal>
    <AlertDialog.Overlay class="veil z-[75]!" />
    <AlertDialog.Content class="float scroll fixed top-1/2 left-1/2 z-[80]! max-h-[88dvh] w-[min(27rem,100vw-1.5rem)] -translate-1/2 rounded-2xl! p-6 outline-none">
      <AlertDialog.Title class="text-lg leading-snug font-semibold">{title}</AlertDialog.Title>
      {#if body}<AlertDialog.Description class="mt-1.5 text-muted">{body}</AlertDialog.Description>{/if}
      {#if children}<div class="mt-4">{@render children()}</div>{/if}
      <div class="mt-6 flex flex-wrap justify-end gap-2">
        <AlertDialog.Cancel class="btn btn-quiet" disabled={busy}>{cancel}</AlertDialog.Cancel>
        <button class={["btn", danger ? "btn-red" : "btn-blue"]} disabled={busy || disabled} onclick={go}>{#if busy}<span class="spinner"></span>{/if}{action}</button>
      </div>
    </AlertDialog.Content>
  </AlertDialog.Portal>
</AlertDialog.Root>
