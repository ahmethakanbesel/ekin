<script lang="ts">
  import { flip } from "svelte/animate";
  import { fade, fly, slide } from "svelte/transition";
  import { cubicOut, quintOut } from "svelte/easing";
  import ArrowLeft from "@lucide/svelte/icons/arrow-left";
  import X from "@lucide/svelte/icons/x";
  import MessageSquare from "@lucide/svelte/icons/message-square";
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
    }, ms(620));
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
  <div class={["min-h-0 flex-col border-line @3xl:flex @3xl:border-r", reading ? "hidden" : "flex"]}>
    <div class="px-4 pt-4 pb-3">
      <h1 class="mb-3 text-xl">Review</h1>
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
    <ul class="min-h-0 flex-1 overflow-y-auto px-2 pb-3">
      {#each shown as p (p.id)}
        <li animate:flip={{ duration: ms(380), easing: quintOut }} out:slide={{ duration: ms(300), easing: cubicOut }}>
          <button
            onclick={() => pick(p.id)}
            aria-current={piece?.id === p.id}
            class={["group flex w-full items-center gap-3 rounded-xl p-2 text-left transition-colors", piece?.id === p.id ? "bg-blue-soft" : "hover:bg-sunk"]}
          >
            <span class="relative shrink-0 overflow-hidden rounded-lg">
              <Art art={p.art} class="h-12 w-[62px]" />
              {#if approving === p.id}<span class="absolute inset-0 grid place-items-center bg-green text-white" in:fade={{ duration: ms(160) }}>{@render tick()}</span>{/if}
            </span>
            <span class="min-w-0 flex-1">
              <span class="line-clamp-2 text-sm leading-[1.3] font-semibold">{p.title}</span>
              <span class="mt-0.5 block text-xs text-muted"><Kind piece={p} /></span>
            </span>
          </button>
        </li>
      {/each}
    </ul>
  </div>

  <div class={["relative min-h-0 min-w-0 flex-col overflow-hidden bg-surface @3xl:flex", reading ? "flex" : "hidden"]}>
    {#if piece}
      <div class="flex min-h-15 flex-wrap items-center gap-2 border-b border-line px-4 py-2.5">
        <button class="btn btn-ghost icon-btn @3xl:hidden" onclick={() => (reading = false)} aria-label="Back to the list"><ArrowLeft /></button>
        <p class="mr-auto text-[13px] text-muted"><span class="font-semibold text-ink">Revision {piece.revision}</span> · {piece.when}</p>
        {#if piece.status === "In review"}
          <button class="btn btn-ghost icon-btn text-muted" onclick={() => { advance(piece); decide(piece, "Rejected"); }} aria-label="Reject" title="Reject"><X /></button>
          <ChangeRequest {piece} {time} sent={() => (chosen = "")} />
          <button class={["btn btn-primary approve", { yes: approving === piece.id }]} onclick={() => approve(piece)}>
            {#if approving === piece.id}{@render tick()}Approved{:else}Approve{/if}
          </button>
        {:else if piece.status === "Drafting"}
          <span class="flex items-center gap-2 text-sm font-semibold text-blue"><span class="spinner"></span>Drafting</span>
        {:else}
          <span class={["text-sm font-semibold", piece.status === "Rejected" ? "text-red" : "text-green"]}>{piece.status}</span>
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
      </div>
    {:else}
      <div class="grid flex-1 place-items-center p-8 text-center" in:fade={{ duration: ms(300), delay: ms(200) }}>
        <div>
          <h2 class="text-xl">{filter === "need" ? "Nothing is waiting for you" : filter === "doing" ? "Nothing is being drafted" : "Nothing is finished yet"}</h2>
          <p class="mx-auto mt-1.5 max-w-[34ch] text-muted">{filter === "need" ? "The next draft lands when a pipeline runs." : "Pieces show up here as pipelines run."}</p>
          <button class="btn btn-plain mt-5 @3xl:hidden" onclick={() => (reading = false)}>Back to the list</button>
        </div>
      </div>
    {/if}
  </div>
</div>

{#snippet tick()}
  <svg class="draw" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path pathLength="1" d="M5 12.5l4.5 4.5L19 7.5" /></svg>
{/snippet}

{#snippet draft(p: Piece)}
  <article class="mx-auto max-w-[760px]">
    {#if p.lines}
      <div class={["grid gap-6", p.kind === "Short" && "@5xl:grid-cols-[250px_1fr]"]}>
        <Player piece={p} bind:time />
        <div>
          <h2 class="mb-2 text-lg">{p.title}</h2>
          <ol class="-mx-2">
            {#each p.lines as l, i}
              <li>
                <button onclick={() => (time = l.at + 0.01)} class={["flex w-full gap-3 rounded-lg px-2 py-1.5 text-left transition-colors duration-300", heard(p, i) ? "bg-blue-soft" : "hover:bg-ground"]}>
                  <span class={["w-8 shrink-0 text-[13px] leading-6 tabular-nums", heard(p, i) ? "font-semibold text-blue" : "text-muted"]}>{clock(l.at)}</span>
                  <span>{l.text}</span>
                </button>
              </li>
            {/each}
          </ol>
        </div>
      </div>
    {:else if p.body}
      <Art art={p.art} class="aspect-[2.6] rounded-2xl" />
      <h2 class="mt-7 text-[28px] leading-[1.12]">{p.title}</h2>
      {#each p.body as para}<p class="mt-4 max-w-[66ch] text-base leading-[1.7]">{para}</p>{/each}
    {:else if p.diff}
      <h2 class="text-xl">{p.title}</h2>
      <p class="mt-1.5 mb-5 max-w-[60ch] text-muted">{p.why}</p>
      <Diff piece={p} />
      <p class="mt-4 text-[13px] text-muted">Approving opens a pull request in your repository.</p>
    {:else}
      <Art art={p.art} title={p.title} class={["rounded-2xl", p.kind === "Short" ? "mx-auto aspect-[9/16] w-[250px]" : "aspect-video"].join(" ")} />
      <p class="mt-5 text-center text-muted">{p.status === "Drafting" ? "The agent is still writing this one. You will see it when the draft is complete." : p.when}</p>
    {/if}
    {#if p.notes.length}
      <h3 class="mt-7 mb-2 text-sm">Your notes</h3>
      <ul class="grid gap-2">
        {#each p.notes as n}
          <li class="flex gap-2.5 text-sm"><MessageSquare class="mt-0.5 text-muted" /><span>{n.text} <span class="text-muted">{n.scope}{n.at !== undefined ? ` at ${clock(n.at)}` : ""}, revision {n.revision}</span></span></li>
        {/each}
      </ul>
    {/if}
  </article>
{/snippet}

<style>
  .approve {
    min-width: 92px;
  }
  .approve.yes {
    background: var(--color-green);
    animation: confirm 0.5s var(--spring);
  }
  @keyframes confirm {
    from {
      scale: 0.94;
    }
  }
</style>
