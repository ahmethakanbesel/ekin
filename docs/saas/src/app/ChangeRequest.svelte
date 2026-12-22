<script lang="ts">
  import { Checkbox, Popover, ToggleGroup } from "bits-ui";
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
  <Popover.Trigger class="btn btn-plain">Request changes</Popover.Trigger>
  <Popover.Portal>
    <Popover.Content align="end" sideOffset={8} collisionPadding={12} class="float w-[min(360px,calc(100vw-24px))] p-4">
      <form onsubmit={send} class="grid gap-3">
        <label for="note" class="font-tall text-2xl leading-none font-extrabold">What should change?</label>
        <ToggleGroup.Root type="single" value={scope} onValueChange={(v) => v && (picked = v)} class="flex flex-wrap gap-1.5" aria-label="Part of the draft">
          {#each scopes as s}
            <ToggleGroup.Item value={s} class="h-8 rounded-[0_9px_0_0] bg-sunk px-2.5 text-[15px] font-semibold transition-colors hover:bg-sky data-[state=on]:bg-soil data-[state=on]:text-white">{s}</ToggleGroup.Item>
          {/each}
        </ToggleGroup.Root>
        <textarea id="note" bind:value={text} rows="3" class="field resize-none" placeholder="Say it the way you would to a colleague"></textarea>
        <div class="flex items-center justify-between gap-3">
          {#if timed}
            <label class="flex cursor-pointer items-center gap-2 text-[15px]">
              <Checkbox.Root bind:checked={stamp} class="tick" />
              Pin to <span class="tabular-nums">{clock(time)}</span>
            </label>
          {/if}
          <button class="btn btn-need ml-auto" disabled={!text.trim()}>Send to agent</button>
        </div>
      </form>
    </Popover.Content>
  </Popover.Portal>
</Popover.Root>

<style>
  :global(.tick) {
    width: 20px;
    height: 20px;
    border: 2px solid var(--color-soil);
    border-radius: 0 8px 0 0;
    background: linear-gradient(var(--color-soil), var(--color-soil)) 0 100% / 100% 0% no-repeat;
    transition: background-size 0.3s var(--grow);
  }
  :global(.tick[data-state="checked"]) {
    background-size: 100% 100%;
  }
</style>
