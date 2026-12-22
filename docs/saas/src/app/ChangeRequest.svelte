<script lang="ts">
  import { Checkbox, Popover, ToggleGroup } from "bits-ui";
  import PenLine from "@lucide/svelte/icons/pen-line";
  import Check from "@lucide/svelte/icons/check";
  import { clock, type Piece } from "../data.svelte";
  import { sendBack } from "../store.svelte";

  let { piece, time, sent }: { piece: Piece; time: number; sent: () => void } = $props();
  let open = $state(false);
  let text = $state("");
  let stamp = $state(true);
  const timed = $derived(piece.kind === "Video" || piece.kind === "Short");
  const scopes = $derived(timed ? ["Script", "Voice", "Visuals", "Music", "Metadata"] : piece.kind === "Article" ? ["Text", "Metadata"] : ["Code"]);
  let picked = $state("");
  const scope = $derived(scopes.includes(picked) ? picked : scopes[0]!);

  function send(e: SubmitEvent) {
    e.preventDefault();
    if (!text.trim()) return;
    open = false;
    sendBack(piece, { scope, text: text.trim(), at: timed && stamp ? Math.floor(time) : undefined });
    text = "";
    sent();
  }
</script>

<Popover.Root bind:open>
  <Popover.Trigger class="btn btn-plain"><PenLine />Request changes</Popover.Trigger>
  <Popover.Portal>
    <Popover.Content align="end" sideOffset={8} collisionPadding={12} class="float pop w-[min(360px,calc(100vw-24px))] p-4">
      <form onsubmit={send} class="grid gap-3">
        <label for="note" class="font-semibold">What should change?</label>
        <ToggleGroup.Root type="single" value={scope} onValueChange={(v) => v && (picked = v)} class="flex flex-wrap gap-1.5" aria-label="Part of the draft">
          {#each scopes as s}
            <ToggleGroup.Item value={s} class="h-7 rounded-lg border border-line px-2.5 text-[13px] font-medium transition-colors hover:bg-ground data-[state=on]:border-ink data-[state=on]:bg-ink data-[state=on]:text-white">{s}</ToggleGroup.Item>
          {/each}
        </ToggleGroup.Root>
        <textarea id="note" bind:value={text} rows="3" class="field resize-none" placeholder="Say it the way you would to a colleague"></textarea>
        <div class="flex items-center justify-between gap-3">
          {#if timed}
            <label class="flex cursor-pointer items-center gap-2 text-[13px]">
              <Checkbox.Root bind:checked={stamp} class="grid size-4.5 place-items-center rounded-[5px] border border-[#b9b9c6] text-white transition-colors data-[state=checked]:border-blue data-[state=checked]:bg-blue">
                {#snippet children({ checked })}{#if checked}<Check class="!size-3.5" strokeWidth={3} />{/if}{/snippet}
              </Checkbox.Root>
              Pin to <span class="tabular-nums">{clock(time)}</span>
            </label>
          {/if}
          <button class="btn btn-primary ml-auto" disabled={!text.trim()}>Send to agent</button>
        </div>
      </form>
    </Popover.Content>
  </Popover.Portal>
</Popover.Root>
