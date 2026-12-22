<script lang="ts">
  import { fade, fly } from "svelte/transition";
  import { flip } from "svelte/animate";
  import Check from "@lucide/svelte/icons/check";
  import Pencil from "@lucide/svelte/icons/message-circle";
  import X from "@lucide/svelte/icons/x";
  import Clock from "@lucide/svelte/icons/clock-3";
  import ArrowUp from "@lucide/svelte/icons/arrow-up";
  import Cover from "../ui/Cover.svelte";
  import Player from "./Player.svelte";
  import Diff from "./Diff.svelte";
  import { pieces, ui, waiting, find, approve, reject, sendBack, label, slot, scopes, stamp } from "../store.svelte";
  import { ms } from "../motion";
  let { toCalendar, full }: { toCalendar: (from: Element | null) => void; full: boolean } = $props();

  const queue = $derived(waiting());
  const drafting = $derived(pieces.filter((p) => p.status === "drafting"));
  const p = $derived(find(ui.current) ?? queue[0]);
  const open = $derived(p?.status === "review");
  let stage = $state<HTMLElement>();
  let box = $state<HTMLTextAreaElement>();
  let time = $state(0);
  let playing = $state(false);
  let noting = $state(false);
  let scope = $state("Script");
  let text = $state("");
  let pinned = $state(true);
  const timed = $derived(p?.kind === "Video" || p?.kind === "Short");

  $effect(() => {
    void ui.current;
    time = 0;
    playing = false;
    noting = false;
    text = "";
  });
  function yes() {
    if (!p || !open) return;
    toCalendar(stage?.querySelector("[data-stage]") ?? null);
    approve(p);
  }
  function note() {
    noting = true;
    playing = false;
    setTimeout(() => box?.focus({ preventScroll: true }), 60);
  }
  function send() {
    if (p && text.trim()) sendBack(p, scope, text.trim(), timed && pinned ? Math.floor(time) : undefined);
  }
  function key(e: KeyboardEvent) {
    if (!full || e.metaKey || e.ctrlKey || e.altKey || (e.target as Element).closest("input,textarea,[role=dialog],[role=menu]")) return;
    const i = queue.findIndex((q) => q.id === p?.id);
    if (e.key === "j" && queue[i + 1]) ui.current = queue[i + 1]!.id;
    else if (e.key === "k" && queue[i - 1]) ui.current = queue[i - 1]!.id;
    else if (e.key === "a") yes();
    else if (e.key === "r" && open) { e.preventDefault(); note(); }
  }
</script>

<svelte:window onkeydown={key} />

<div class="flex h-full flex-col @3xl/shell:flex-row">
  <div class="scroll shrink-0 border-line p-3 @max-3xl/shell:border-b @3xl/shell:w-[256px] @3xl/shell:border-r">
    <h1 class="px-2 pt-1.5 pb-3 text-[17px] @max-3xl/shell:hidden">{queue.length ? "Waiting for you" : "Nothing is waiting"}</h1>
    <ul class="flex gap-1 @3xl/shell:flex-col">
      {#each queue as q (q.id)}
        <li animate:flip={{ duration: ms(360) }} out:fade={{ duration: 100 }} in:fly={{ y: 14, duration: ms(360) }} class="shrink-0">
          <button class="flex w-full items-center gap-3 rounded-xl p-2 text-left transition-colors hover:bg-fill aria-pressed:bg-corn-soft @max-3xl/shell:w-[230px]" aria-pressed={q.id === p?.id} onclick={() => (ui.current = q.id)}>
            <Cover art={q.art} class="h-11 w-14 shrink-0 rounded-lg" />
            <span class="min-w-0"><span class="line-clamp-2 text-[13.5px] leading-[1.3] font-medium">{q.title}</span><span class="num mt-0.5 block text-[12.5px] text-muted">{label(q)}</span></span>
          </button>
        </li>
      {/each}
    </ul>
    {#if drafting.length}
      <h2 class="px-2 pt-6 pb-2 text-[13px] text-muted @max-3xl/shell:hidden">Being drafted</h2>
      <ul class="@max-3xl/shell:hidden">
        {#each drafting as d (d.id)}
          <li class="flex items-center gap-2.5 px-2 py-1.5 text-[13.5px]" in:fade={{ duration: 200 }}><span class="spinner text-corn-ink"></span><span class="min-w-0 truncate">{d.title}</span></li>
        {/each}
      </ul>
    {/if}
  </div>

  <div class="relative min-h-0 min-w-0 flex-1">
    {#if p}
      {#key p.id + p.status}
        <div bind:this={stage} class="stage scroll h-full px-4 pt-4 pb-32 @4xl/shell:px-7 @4xl/shell:pt-6" in:fade={{ duration: 220, delay: ms(60) }}>
          <div class="mx-auto max-w-[780px]">
            {#if p.kind === "Video" || p.kind === "Short"}
              <Player piece={p} bind:time bind:playing />
              <div class="mt-5 flex flex-wrap items-baseline justify-between gap-x-4"><h2 class="text-xl">{p.title}</h2><span class="text-[13.5px] text-muted">Revision {p.rev}, from {p.pipeline}</span></div>
              <ul class="mt-3 -mx-2">
                {#each p.lines ?? [] as l, i}
                  {const now = $derived(l.at <= time && time < (p.lines?.[i + 1]?.at ?? Infinity) && (playing || time > 0))}
                  <li>
                    <button class="flex w-full gap-4 rounded-lg px-2 py-1.5 text-left transition-colors hover:bg-fill {now ? 'bg-corn-soft' : ''}" onclick={() => (time = l.at + 0.01)}><time class="w-8 shrink-0 text-[13px] leading-[1.6] text-muted">{stamp(l.at)}</time><span>{l.text}</span></button>
                    {#each p.notes.filter((n) => n.at !== undefined && n.at >= l.at && n.at < (p.lines?.[i + 1]?.at ?? Infinity)) as n}
                      <p class="mt-0.5 mb-2 ml-14 text-[13.5px] text-muted"><span class="font-medium text-corn-ink">Note on revision {n.rev}, {n.scope.toLowerCase()}:</span> {n.text}</p>
                    {/each}
                  </li>
                {/each}
              </ul>
            {:else if p.kind === "Article"}
              <article class="overflow-hidden rounded-[14px] border border-line" data-stage>
                <Cover art={p.art} class="h-44 w-full" />
                <div class="mx-auto max-w-[62ch] px-6 py-8">
                  <h2 class="text-[28px] leading-tight">{p.title}</h2>
                  <p class="mt-2 mb-6 text-[13.5px] text-muted">Revision {p.rev}, from {p.pipeline}</p>
                  {#each p.body ?? [] as b}<p class="mb-4 text-base leading-[1.7]">{b}</p>{/each}
                </div>
              </article>
            {:else}
              <div data-stage class="rounded-[14px] bg-surface">
                <h2 class="text-[26px] leading-tight">{p.title}</h2>
                <p class="mt-2 max-w-[60ch] text-muted">Six posts share the title “Blog”, so search results cannot tell them apart. This change gives each its own title and description.</p>
                <div class="mt-6 grid gap-3 @4xl/shell:grid-cols-2">
                  {#each [["In search today", "Blog", "No description. The engine picks a sentence from the page."], ["After this change", "Why your brain loves “later” | Northwind", "Procrastination is a mood repair strategy, and you can outsmart it."]] as [when, head, desc], i}
                    <div class="rounded-xl p-4 {i ? 'bg-corn-soft' : 'bg-fill'}"><p class="mb-3 text-[13px] text-muted">{when}</p><p class="text-[17px] leading-snug font-medium text-corn-ink">{head}</p><p class="mt-1 text-[13.5px]">{desc}</p></div>
                  {/each}
                </div>
                <p class="mt-6 mb-2 font-mono text-[12.5px] text-muted">src/layouts/post.astro</p>
                <Diff lines={p.diff ?? []} />
              </div>
            {/if}
          </div>
        </div>
      {/key}

      <div class="under" aria-hidden="true"></div>
      <!-- One bar, two shapes: the decision, and the note that opens out of it. -->
      <div class="pointer-events-none absolute inset-x-0 bottom-4 grid justify-items-center px-3">
        {#if open}
          <div class={["bar pointer-events-auto", { noting }]} in:fly={{ y: 24, duration: ms(420) }} out:fade={{ duration: 100 }}>
            <div class="note" inert={!noting}>
              <div class="min-h-0 overflow-hidden">
                <form class="px-3 pt-3 pb-1" onsubmit={(e) => { e.preventDefault(); send(); }}>
                  <div class="flex flex-wrap gap-1" role="group" aria-label="What the note is about">
                    {#each timed ? scopes : ["Text", "Structure", "Metadata"] as s}<button type="button" class="h-7 rounded-full px-2.5 text-[13px] font-medium text-muted transition-colors hover:bg-fill aria-pressed:bg-corn-soft aria-pressed:text-corn-ink" aria-pressed={scope === s} onclick={() => (scope = s)}>{s}</button>{/each}
                  </div>
                  <textarea bind:this={box} bind:value={text} rows="2" class="mt-2 block w-full resize-none bg-transparent px-1 outline-none placeholder:text-muted" aria-label="What should change" placeholder="What should change?" onkeydown={(e) => { if (e.key === "Escape") noting = false; if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); send(); } }}></textarea>
                </form>
              </div>
            </div>
            <div class="actions flex items-center justify-between gap-1 p-1.5">
              {#if noting}
                <button class="btn btn-bare btn-icon rounded-full" aria-label="Close the note" onclick={() => (noting = false)}><X /></button>
                {#if timed}<button class="btn rounded-full px-3 {pinned ? 'bg-corn-soft text-corn-ink' : 'text-muted'}" aria-pressed={pinned} onclick={() => (pinned = !pinned)}><Clock /><span class="num">At {stamp(time)}</span></button>{/if}
                <button class="btn btn-corn ml-auto rounded-full" disabled={!text.trim()} onclick={send}><ArrowUp />Send back</button>
              {:else}
                <button class="btn btn-bare rounded-full" onclick={() => reject(p)}><X /><span class="@max-lg/shell:sr-only">Reject</span></button>
                <button class="btn btn-bare rounded-full" onclick={note}><Pencil />Request changes</button>
                <button class="btn btn-corn rounded-full pr-4" onclick={yes}><Check />Approve</button>
              {/if}
            </div>
          </div>
        {:else}
          <p class="float pointer-events-auto rounded-full px-4 py-2 text-sm" in:fade={{ duration: 200 }}>{p.status === "scheduled" ? `Goes out ${slot(p)}` : p.status === "drafting" ? `Ekin is writing revision ${p.rev}` : p.status === "published" ? `Published ${slot(p)}` : "Rejected"}</p>
        {/if}
      </div>
    {/if}
  </div>
</div>

<style>
  .stage {
    container-type: size;
  }
  .under {
    position: absolute;
    inset: auto 12px 0 0;
    height: 96px;
    pointer-events: none;
    background: linear-gradient(transparent, var(--c-surface) 70%);
  }
  .bar {
    width: 392px;
    max-width: 100%;
    background: var(--c-raised);
    border: 1px solid var(--c-line);
    border-radius: 26px;
    box-shadow: var(--sh-float);
    transition: width var(--move) var(--spring);
  }
  .bar.noting {
    width: 500px;
  }
  .note {
    display: grid;
    grid-template-rows: 0fr;
    opacity: 0;
    transition:
      grid-template-rows var(--move) var(--settle),
      opacity 0.2s;
  }
  .noting .note {
    grid-template-rows: 1fr;
    opacity: 1;
  }
  @container shell (max-width: 32rem) {
    .bar {
      width: 330px;
    }
    .actions :global(.btn:not(.btn-icon)) {
      padding-inline: 11px;
    }
  }
</style>
