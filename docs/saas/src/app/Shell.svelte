<script lang="ts">
  import { Command, Dialog, DropdownMenu } from "bits-ui";
  import { fly } from "svelte/transition";
  import { quintOut } from "svelte/easing";
  import Sun from "@lucide/svelte/icons/sun";
  import Inbox from "@lucide/svelte/icons/inbox";
  import CalendarDays from "@lucide/svelte/icons/calendar-days";
  import Globe from "@lucide/svelte/icons/globe";
  import MessagesSquare from "@lucide/svelte/icons/messages-square";
  import Search from "@lucide/svelte/icons/search";
  import Plus from "@lucide/svelte/icons/plus";
  import ChevronsUpDown from "@lucide/svelte/icons/chevrons-up-down";
  import Mark from "../ui/Mark.svelte";
  import Art from "../ui/Art.svelte";
  import Count from "../ui/Count.svelte";
  import Segmented from "../ui/Segmented.svelte";
  import Today from "./Today.svelte";
  import Review from "./Review.svelte";
  import Pipelines from "./Pipelines.svelte";
  import Site from "./Site.svelte";
  import Answers from "./Answers.svelte";
  import { pieces, waiting, type Kind } from "../data.svelte";
  import { ms, request, site } from "../store.svelte";
  import { go, route } from "../router.svelte";

  let { embedded = false }: { embedded?: boolean } = $props();
  const nav = [
    { id: "today", label: "Today", icon: Sun },
    { id: "review", label: "Review", icon: Inbox },
    { id: "pipelines", label: "Pipelines", icon: CalendarDays },
    { id: "site", label: "Site", icon: Globe },
    { id: "visibility", label: "AI answers", icon: MessagesSquare },
  ];
  // Inside the landing page the window keeps its own place; as the app it follows the address.
  let local = $state("review");
  const path = $derived(embedded ? local : route.path.replace(/^app\/?/, "") || "today");
  const page = $derived(nav.find((n) => n.id === path.split("/")[0])?.id ?? "today");
  const target = $derived(path.split("/")[1] ?? "");
  const to = (p: string) => (embedded ? (local = p) : go(`app/${p}`));
  const open = (id: string) => to(`review/${id}`);

  let finding = $state(false);
  let asking = $state(false);
  let idea = $state("");
  let kind = $state<Kind>("Video");
  function ask(prompt = "") {
    idea = prompt;
    kind = prompt ? "Article" : "Video";
    finding = false;
    asking = true;
  }
  function submit(e: SubmitEvent) {
    e.preventDefault();
    if (!idea.trim()) return;
    request(idea.trim(), kind);
    asking = false;
  }
  function keys(e: KeyboardEvent) {
    if (!embedded && (e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
      e.preventDefault();
      finding = !finding;
    }
  }
  const run = (f: () => void) => () => {
    finding = false;
    f();
  };
</script>

<svelte:window onkeydown={keys} />

<div class={["@container", embedded ? "h-full" : "h-dvh"]}>
  <div class="flex h-full flex-col-reverse bg-ground @3xl:grid @3xl:grid-cols-[214px_1fr]">
    <aside class="border-line max-@3xl:border-t @3xl:flex @3xl:flex-col @3xl:border-r @3xl:p-3">
      <DropdownMenu.Root>
        <DropdownMenu.Trigger class="mb-3 hidden items-center gap-2.5 rounded-xl p-1.5 text-left transition-colors hover:bg-sunk @3xl:flex">
          <span class="grid size-8 shrink-0 place-items-center rounded-[9px] bg-ink text-white"><Mark size={20} /></span>
          <span class="min-w-0 flex-1"><span class="block text-sm leading-tight font-semibold">Ekin</span><span class="block truncate text-xs text-muted">{site.host}</span></span>
          <ChevronsUpDown class="!size-4 text-muted" />
        </DropdownMenu.Trigger>
        <DropdownMenu.Portal>
          <DropdownMenu.Content align="start" sideOffset={6} class="float pop w-52 p-1.5">
            <DropdownMenu.Item class="menu" onSelect={() => go("start")}>Connect another site</DropdownMenu.Item>
            <DropdownMenu.Item class="menu" onSelect={() => go("")}>Back to the website</DropdownMenu.Item>
          </DropdownMenu.Content>
        </DropdownMenu.Portal>
      </DropdownMenu.Root>

      <nav class="nav flex @3xl:grid @3xl:gap-0.5" aria-label={embedded ? "Demo" : "Main"} style:--at={nav.findIndex((n) => n.id === page)}>
        {#each nav as n (n.id)}
          <button onclick={() => to(n.id)} aria-current={page === n.id ? "page" : undefined} class="item">
            <n.icon /><span>{n.label}</span>
            {#if n.id === "review" && waiting().length}<b><Count value={waiting().length} /></b>{/if}
          </button>
        {/each}
        <button class="item @3xl:!hidden" onclick={() => ask()}><Plus /><span>Request</span></button>
      </nav>

      <div class="mt-auto hidden gap-1.5 @3xl:grid">
        {#if !embedded}<button class="btn btn-ghost !justify-start !px-2.5 !font-medium text-muted" onclick={() => (finding = true)}><Search />Find<kbd class="ml-auto font-sans text-xs">⌘K</kbd></button>{/if}
        <button class="btn btn-plain" onclick={() => ask()}><Plus />New request</button>
      </div>
    </aside>

    <main class="relative grid min-h-0 min-w-0 flex-1 overflow-hidden">
      {#key page}
        <div class={["col-start-1 row-start-1 min-h-0 min-w-0", page === "review" ? "" : "overflow-y-auto"]} in:fly={{ y: 10, duration: ms(380), easing: quintOut }}>
          {#if page === "today"}<Today {open} />
          {:else if page === "review"}{#key target}<Review {embedded} start={target} />{/key}
          {:else if page === "pipelines"}<Pipelines />
          {:else if page === "site"}<Site {open} />
          {:else}
            <div class="page">
              <h1 class="text-2xl">AI answers</h1>
              <p class="mt-1 mb-6 text-muted">Questions your buyers ask, and where each model names you in its answer.</p>
              <div class="overflow-hidden rounded-2xl border border-line bg-surface"><Answers act={ask} /></div>
            </div>
          {/if}
        </div>
      {/key}
    </main>
  </div>
</div>

<Dialog.Root bind:open={asking}>
  <Dialog.Portal>
    <Dialog.Overlay class="veil fixed inset-0 z-50 bg-[#1a1a22]/30" />
    <Dialog.Content class="float fixed inset-x-0 top-[14vh] mx-auto w-[min(520px,calc(100%-24px))] p-5">
      <Dialog.Title class="text-lg">What should Ekin make?</Dialog.Title>
      <Dialog.Description class="mt-0.5 mb-4 text-muted">You will review the draft before anything is published.</Dialog.Description>
      <form onsubmit={submit} class="grid gap-4">
        <textarea bind:value={idea} rows="3" class="field resize-none" aria-label="Idea" placeholder="Explain why deadlines feel far away until they do not"></textarea>
        <div class="flex flex-wrap items-center justify-between gap-3">
          <Segmented bind:value={kind} label="Format" options={[{ id: "Video", label: "Video" }, { id: "Short", label: "Short" }, { id: "Article", label: "Article" }]} />
          <div class="ml-auto flex gap-2"><Dialog.Close class="btn btn-ghost">Cancel</Dialog.Close><button class="btn btn-primary" disabled={!idea.trim()}>Start draft</button></div>
        </div>
      </form>
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>

<Dialog.Root bind:open={finding}>
  <Dialog.Portal>
    <Dialog.Overlay class="veil fixed inset-0 z-50 bg-[#1a1a22]/20" />
    <Dialog.Content class="float fixed inset-x-0 top-[14vh] mx-auto w-[min(560px,calc(100%-24px))] overflow-hidden">
      <Dialog.Title class="sr-only">Find</Dialog.Title>
      <Command.Root>
        <Command.Input class="h-13 w-full border-b border-line px-4 text-base outline-none placeholder:text-muted" placeholder="Find a piece or a page" />
        <Command.List class="max-h-[46vh] overflow-y-auto p-1.5">
          <Command.Viewport>
            <Command.Empty class="px-3 py-8 text-center text-muted">Nothing matches that.</Command.Empty>
            <Command.Item class="menu" value="new request" onSelect={() => ask()}><Plus />New request</Command.Item>
            {#each nav as n}<Command.Item class="menu" value={n.label} onSelect={run(() => to(n.id))}><n.icon />{n.label}</Command.Item>{/each}
            {#each pieces as p (p.id)}
              <Command.Item class="menu" value="{p.title} {p.id}" onSelect={run(() => open(p.id))}><Art art={p.art} class="h-6 w-8 shrink-0 rounded-[5px]" /><span class="truncate">{p.title}</span><span class="ml-auto text-[13px] text-muted">{p.status}</span></Command.Item>
            {/each}
          </Command.Viewport>
        </Command.List>
      </Command.Root>
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>

<style>
  :global(.page) {
    max-width: 1040px;
    margin-inline: auto;
    padding: 28px clamp(16px, 4cqw, 40px) 56px;
  }
  :global(.menu) {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 10px;
    border-radius: 10px;
    font-size: 14px;
    font-weight: 500;
    cursor: pointer;
    outline: none;
  }
  :global(.menu[data-highlighted]),
  :global(.menu[data-selected]) {
    background: var(--color-sunk);
  }
  .nav {
    position: relative;
  }
  .item {
    position: relative;
    display: flex;
    flex: 1;
    flex-direction: column;
    align-items: center;
    gap: 2px;
    padding: 8px 2px 10px;
    font-size: 11px;
    font-weight: 600;
    white-space: nowrap;
    color: var(--color-muted);
    transition: color 0.2s;
  }
  .item:hover,
  .item[aria-current] {
    color: var(--color-ink);
  }
  .item b {
    position: absolute;
    top: 4px;
    left: calc(50% + 6px);
    min-width: 17px;
    padding-inline: 5px;
    border-radius: 9px;
    background: var(--color-blue);
    color: #fff;
    font-size: 11px;
    line-height: 17px;
    text-align: center;
  }
  @container (min-width: 48rem) {
    .nav::before {
      content: "";
      position: absolute;
      inset-inline: 0;
      top: 0;
      height: 36px;
      border-radius: 10px;
      background: #fff;
      box-shadow:
        0 0 0 1px var(--color-line),
        0 1px 3px rgb(26 26 60 / 0.06);
      translate: 0 calc(var(--at) * 38px);
      transition: translate 0.5s var(--spring);
    }
    .item {
      flex-direction: row;
      gap: 10px;
      height: 36px;
      padding: 0 10px;
      font-size: 14px;
    }
    .item b {
      position: static;
      margin-left: auto;
      font-size: 12px;
      line-height: 19px;
    }
  }
</style>
