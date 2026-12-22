<script lang="ts">
  import { flip } from "svelte/animate";
  import { fade, fly, slide } from "svelte/transition";
  import { cubicOut, quintOut } from "svelte/easing";
  import ArrowLeft from "@lucide/svelte/icons/arrow-left";
  import Art from "../ui/Art.svelte";
  import Kind from "../ui/Kind.svelte";
  import Segmented from "../ui/Segmented.svelte";
  import Player from "./Player.svelte";
  import Diff from "./Diff.svelte";
  import ChangeRequest from "./ChangeRequest.svelte";
  import { clock, pieces, waiting, type Piece } from "../data.svelte";
  import { decide, ms } from "../store.svelte";

  let { embedded = false, start = "" }: { embedded?: boolean; start?: string } = $props();

  type Filter = "need" | "doing" | "done";
  const groups: Record<Filter, (p: Piece) => boolean> = {
    need: (p) => p.status === "In review",
    doing: (p) => p.status === "Drafting",
    done: (p) => p.status !== "In review" && p.status !== "Drafting",
  };
  const initial = () => pieces.find((p) => p.id === start);
  let filter = $state<Filter>((["need", "doing", "done"] as const).find((f) => initial() && groups[f](initial()!)) ?? "need");
  const shown = $derived(pieces.filter(groups[filter]));
  let chosen = $state(initial()?.id ?? "");
  const piece = $derived(shown.find((p) => p.id === chosen) ?? shown[0]);
  let reading = $state(!!initial()); // narrow layouts show one pane at a time
  let time = $state(0);
  let approving = $state("");

  $effect(() => {
    void piece?.id;
    time = 0;
  });

  const heard = (p: Piece, i: number) => time > 0 && time >= p.lines![i]!.at && time < (p.lines![i + 1]?.at ?? Infinity);

  function pick(id: string) {
    chosen = id;
    reading = true;
  }
  function advance(from: Piece) {
    const i = shown.indexOf(from);
    chosen = (shown[i + 1] ?? shown[i - 1])?.id ?? "";
  }
  function approve(p: Piece) {
    if (approving) return;
    approving = p.id;
    setTimeout(() => {
      advance(p);
      decide(p, "Ready");
      approving = "";
    }, ms(760));
  }
  function keys(e: KeyboardEvent) {
    if (embedded || e.metaKey || e.ctrlKey || e.altKey || (e.target as HTMLElement).closest("input, textarea, [role=dialog], [role=slider], [role=radio]")) return;
    const step = { j: 1, k: -1 }[e.key];
    if (step && piece) chosen = shown[Math.max(0, Math.min(shown.length - 1, shown.indexOf(piece) + step))]!.id;
    if (e.key === "a" && piece?.status === "In review") approve(piece);
  }
</script>

<svelte:window onkeydown={keys} />

<div class="grid h-full min-h-0 @3xl:grid-cols-[minmax(240px,300px)_1fr]">
  <div class={["min-h-0 flex-col @3xl:flex", reading ? "hidden" : "flex"]}>
    <div class="px-4 pt-4 pb-3">
      <h1 class="t1 mb-3">Review</h1>
      <Segmented
        bind:value={filter}
        label="Show"
        options={[
          { id: "need", label: "Needs you", count: waiting().length },
          { id: "doing", label: "Drafting" },
          { id: "done", label: "Done" },
        ]}
      />
    </div>
    <ul class="min-h-0 flex-1 overflow-y-auto px-4 pb-3">
      {#each shown as p (p.id)}
        <li animate:flip={{ duration: ms(380), easing: quintOut }} out:slide={{ duration: ms(300), easing: cubicOut }}>
          <button
            onclick={() => pick(p.id)}
            aria-current={piece?.id === p.id}
            class={["entry", piece?.id === p.id && "on", p.status === "In review" && "wait"]}
          >
            <span class="relative shrink-0 overflow-hidden rounded-[0_14px_0_0]">
              <Art art={p.art} class="h-13 w-16" />
              {#if approving === p.id}<span class="rise absolute inset-0 bg-soil"></span>{/if}
            </span>
            <span class="min-w-0 flex-1">
              <span class="line-clamp-2 leading-[1.2] font-bold">{p.title}</span>
              <span class="mt-0.5 block text-sm"><Kind piece={p} /></span>
            </span>
          </button>
        </li>
      {/each}
    </ul>
  </div>

  <div class={["relative min-h-0 min-w-0 flex-col overflow-hidden bg-surface @3xl:flex", reading ? "flex" : "hidden"]}>
    {#if piece}
      <div class="flex min-h-15 flex-wrap items-center gap-2 border-b-4 border-need px-4 py-2.5">
        <button class="btn btn-plain !px-3 @3xl:!hidden" onclick={() => (reading = false)} aria-label="Back to the list"><ArrowLeft /></button>
        <p class="mr-auto"><span class="font-bold">Revision {piece.revision}</span><span class="block text-sm text-muted">{piece.when}</span></p>
        {#if piece.status === "In review"}
          <button class="btn btn-plain" onclick={() => { advance(piece); decide(piece, "Rejected"); }}>Reject</button>
          <ChangeRequest {piece} {time} sent={() => (chosen = "")} />
          <button class="btn btn-need" onclick={() => approve(piece)}>Approve</button>
        {:else if piece.status === "Drafting"}
          <span class="flex items-center gap-2 font-bold"><span class="growing"></span>Drafting</span>
        {:else}
          <span class={["font-bold", piece.status === "Rejected" && "text-red"]}>{piece.status}</span>
        {/if}
      </div>
      <div class="relative grid min-h-0 flex-1">
        {#key piece.id}
          <div
            class="col-start-1 row-start-1 overflow-y-auto overscroll-contain px-4 py-5 @5xl:px-8"
            in:fly={{ y: 18, duration: ms(460), delay: ms(60), easing: quintOut }}
            out:fly={{ y: -26, duration: ms(200), easing: cubicOut }}
          >
            {@render draft(piece)}
          </div>
        {/key}
        {#if approving}<div class="rise crossing" role="status"><span>Over the line</span></div>{/if}
      </div>
    {:else}
      <div class="grid flex-1 place-items-center p-8 text-center" in:fade={{ duration: ms(300), delay: ms(200) }}>
        <div>
          <h2 class="t1">{filter === "need" ? "Nothing is waiting for you" : filter === "doing" ? "Nothing is being drafted" : "Nothing is finished yet"}</h2>
          <p class="mx-auto mt-1.5 max-w-[34ch] text-muted">{filter === "need" ? "The next draft lands when a pipeline runs." : "Pieces show up here as pipelines run."}</p>
          <button class="btn btn-plain mt-5 @3xl:hidden" onclick={() => (reading = false)}>Back to the list</button>
        </div>
      </div>
    {/if}
  </div>
</div>

{#snippet draft(p: Piece)}
  <article class="mx-auto max-w-[760px]">
    {#if p.lines}
      <div class={["grid gap-6", p.kind === "Short" && "@5xl:grid-cols-[250px_1fr]"]}>
        <Player piece={p} bind:time />
        <div>
          <h2 class="t2 mb-2">{p.title}</h2>
          <ol class="-mx-2">
            {#each p.lines as l, i}
              <li>
                <button onclick={() => (time = l.at + 0.01)} class={["flex w-full gap-3 px-2 py-1.5 text-left transition-colors duration-300", heard(p, i) ? "bg-leaf" : "hover:bg-sunk"]}>
                  <span class={["w-9 shrink-0 text-[15px] tabular-nums", heard(p, i) ? "font-bold" : "text-muted"]}>{clock(l.at)}</span>
                  <span>{l.text}</span>
                </button>
              </li>
            {/each}
          </ol>
        </div>
      </div>
    {:else if p.body}
      <Art art={p.art} class="aspect-[2.6] rounded-[0_40px_0_0]" />
      <h2 class="mt-7 text-[46px]">{p.title}</h2>
      {#each p.body as para}<p class="mt-4 max-w-[66ch] text-lg leading-[1.6]">{para}</p>{/each}
    {:else if p.diff}
      <h2 class="text-[40px]">{p.title}</h2>
      <p class="mt-1.5 mb-5 max-w-[60ch] text-muted">{p.why}</p>
      <Diff piece={p} />
      <p class="mt-4 text-muted">Approving opens a pull request in your repository.</p>
    {:else}
      <Art art={p.art} title={p.title} class={["rounded-[0_40px_0_0]", p.kind === "Short" ? "mx-auto aspect-[9/16] w-[250px]" : "aspect-video"].join(" ")} />
      <p class="mt-5 text-center text-muted">{p.status === "Drafting" ? "The agent is still writing this one. You will see it when the draft is complete." : p.when}</p>
    {/if}
    {#if p.notes.length}
      <h3 class="mt-7 mb-2 font-bold">Your notes</h3>
      <ul class="grid gap-2">
        {#each p.notes as n}
          <li class="border-t border-line pt-2"><span>{n.text} <span class="text-muted">{n.scope}{n.at !== undefined ? ` at ${clock(n.at)}` : ""}, revision {n.revision}</span></span></li>
        {/each}
      </ul>
    {/if}
  </article>
{/snippet}

<style>
  .entry {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    margin-bottom: 6px;
    padding: 6px 10px 6px 6px;
    text-align: left;
    border-radius: 0 20px 0 0;
    background: linear-gradient(var(--sel, var(--color-leaf)), var(--sel, var(--color-leaf))) 0 100% / 100% 0% no-repeat var(--color-sunk);
    transition: background-size 0.4s var(--grow);
  }
  .entry.wait {
    --sel: var(--color-need);
  }
  .entry:hover {
    background-size: 100% 10%;
  }
  .entry.on {
    background-size: 100% 100%;
  }
  .rise {
    animation: grow 0.55s var(--grow) both;
  }
  .crossing {
    grid-area: 1/1;
    z-index: 2;
    display: flex;
    align-items: flex-end;
    padding: 28px;
    background: var(--color-soil);
    color: #fff;
    border-radius: 0 72px 0 0;
    font-family: var(--font-tall);
    font-weight: 800;
    font-size: clamp(56px, 13cqw, 150px);
    line-height: 0.85;
  }
</style>
