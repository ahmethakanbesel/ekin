<script lang="ts">
  import { tick } from "svelte";
  import { DropdownMenu } from "bits-ui";
  import Check from "@lucide/svelte/icons/check";
  import Dots from "@lucide/svelte/icons/ellipsis";
  import Cover from "../ui/Cover.svelte";
  import { pieces, days, firstDate, today, label, toast, type Piece } from "../store.svelte";
  import { settleFrom } from "../motion";
  let { open }: { open: (id: string) => void } = $props();
  let root = $state<HTMLElement>();
  let held = $state<{ id: string; dx: number; dy: number; over: number } | null>(null);
  const on = (d: number) => pieces.filter((p) => p.day === d && p.status !== "rejected").sort((a, b) => a.time.localeCompare(b.time));
  const movable = (p: Piece) => p.status === "scheduled" || p.status === "review";

  async function move(p: Piece, day: number) {
    if (p.day === day) return;
    const el = () => root?.querySelector(`[data-card="${p.id}"]`);
    const was = el()!.getBoundingClientRect();
    p.day = day;
    held = null;
    await tick();
    settleFrom(el(), was);
    toast(`Moved to ${days[day]} at ${p.time}`);
  }
  function grab(e: PointerEvent, p: Piece) {
    if (!movable(p) || e.button || e.pointerType === "touch" || (e.target as Element).closest("[data-menu]")) return;
    const { clientX: x, clientY: y } = e;
    const stop = new AbortController();
    const opt = { signal: stop.signal };
    let moved = false;
    addEventListener("pointermove", (m) => {
      if (!moved && Math.hypot(m.clientX - x, m.clientY - y) < 5) return;
      moved = true;
      const col = document.elementsFromPoint(m.clientX, m.clientY).find((n) => n.closest("[data-day]"))?.closest<HTMLElement>("[data-day]");
      const over = Number(col?.dataset.day ?? p.day);
      held = { id: p.id, dx: m.clientX - x, dy: m.clientY - y, over: over > today ? over : p.day };
    }, opt);
    const end = async () => {
      stop.abort();
      if (!held) return;
      addEventListener("click", (c) => { c.stopPropagation(); c.preventDefault(); }, { capture: true, once: true, signal: AbortSignal.timeout(60) });
      if (held.over !== p.day) return move(p, held.over);
      const el = root!.querySelector(`[data-card="${p.id}"]`)!;
      const was = el.getBoundingClientRect();
      held = null;
      await tick();
      settleFrom(el, was);
    };
    addEventListener("pointerup", end, opt);
    addEventListener("pointercancel", end, opt);
  }
</script>

<div class="flex h-full flex-col px-4 pt-5 @4xl/shell:px-7">
  <h1 class="text-2xl">This week</h1>
  <p class="mt-1 mb-5 text-muted">Drag a piece to another day. Dashed pieces still need your approval before they can go out.</p>
  <div bind:this={root} class="scroll -mx-4 min-h-0 flex-1 border-t border-line @4xl/shell:-mx-7">
    <div class="grid min-h-full min-w-[840px] grid-cols-7">
      {#each days as d, i}
        <section class={[`day border-line px-2 pt-3 pb-6 ${i ? 'border-l' : ''}`, { over: held?.over === i && pieces.find((p) => p.id === held?.id)?.day !== i }]} data-day={i} aria-label={d}>
          <h2 class="mb-3 flex items-center gap-1.5 px-1 text-[13px] {i < today ? 'text-muted' : ''}">{d.slice(0, 3)}<span class="num grid h-6 min-w-6 place-items-center rounded-full {i === today ? 'bg-corn font-semibold text-navy' : 'font-normal text-muted'}">{firstDate + i}</span></h2>
          <ul class="grid gap-2">
            {#each on(i) as p (p.id)}
              {const h = $derived(held?.id === p.id ? held : null)}
              <li data-card={p.id} class={["card group", { held: h, ghost: p.status === "review" || p.status === "drafting", movable: movable(p) }]} style={h ? `translate:${h.dx}px ${h.dy}px` : ""} onpointerdown={(e) => grab(e, p)}>
                <button class="block w-full text-left" onclick={() => open(p.id)} draggable="false">
                  <Cover art={p.art} class="h-14 w-full rounded-[7px]" />
                  <span class="mt-1.5 line-clamp-3 px-0.5 text-[12.5px] leading-[1.3] font-medium">{p.title}</span>
                  <span class="num mt-1 flex items-center gap-1 px-0.5 text-[12px] text-muted">{#if p.status === "published"}<Check class="size-3.5 text-green" />{:else if p.status === "drafting"}<span class="spinner size-3"></span>{/if}{p.time}, {label(p).split(" ")[0]?.toLowerCase()}</span>
                </button>
                {#if movable(p)}
                  <DropdownMenu.Root>
                    <DropdownMenu.Trigger data-menu class="absolute top-2 right-2 grid size-7 place-items-center rounded-lg bg-white text-navy opacity-0 shadow-control transition-opacity group-hover:opacity-100 focus-visible:opacity-100 data-[state=open]:opacity-100 pointer-coarse:opacity-100" aria-label="Move {p.title}"><Dots /></DropdownMenu.Trigger>
                    <DropdownMenu.Portal><DropdownMenu.Content class="float menu" align="end" sideOffset={5}>
                      {#each days as name, n}{#if n > today}<DropdownMenu.Item class="menu-item" onSelect={() => move(p, n)}>Move to {name}{#if n === p.day}<Check class="ml-auto" />{/if}</DropdownMenu.Item>{/if}{/each}
                    </DropdownMenu.Content></DropdownMenu.Portal>
                  </DropdownMenu.Root>
                {/if}
              </li>
            {/each}
          </ul>
        </section>
      {/each}
    </div>
  </div>
</div>

<style>
  .day {
    transition: background-color 0.18s;
  }
  .over {
    background: var(--c-corn-soft);
  }
  .card {
    position: relative;
    padding: 5px 5px 8px;
    border-radius: 11px;
    background: var(--c-raised);
    border: 1px solid var(--c-line);
    user-select: none;
    transition:
      box-shadow 0.2s,
      rotate var(--move) var(--spring),
      scale var(--move) var(--spring);
  }
  .movable {
    cursor: grab;
  }
  .movable :global(button) {
    cursor: inherit;
  }
  .ghost {
    border: 1px dashed light-dark(#a39d96, #6d6862);
    background: transparent;
  }
  .held {
    z-index: 5;
    pointer-events: none;
    background: var(--c-raised);
    box-shadow: var(--sh-float);
    scale: 1.04;
    rotate: 1.6deg;
  }
</style>
