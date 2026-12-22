<script lang="ts">
  import { Command, Dialog, DropdownMenu } from "bits-ui";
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
  import { request, site } from "../store.svelte";
  import { go, route } from "../router.svelte";

  let { embedded = false }: { embedded?: boolean } = $props();
  const nav = [
    { id: "today", label: "Today" },
    { id: "review", label: "Review" },
    { id: "pipelines", label: "Pipelines" },
    { id: "site", label: "Site" },
    { id: "visibility", label: "AI answers" },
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
  <div class="flex h-full flex-col-reverse bg-ground @3xl:grid @3xl:grid-cols-[208px_1fr]">
    <aside class="on-soil bg-soil text-white @3xl:flex @3xl:flex-col @3xl:p-4">
      <DropdownMenu.Root>
        <DropdownMenu.Trigger class="mb-6 hidden items-center gap-2 text-left @3xl:flex">
          <span class="shrink-0 text-need"><Mark size={34} /></span>
          <span class="min-w-0 flex-1"><span class="block font-tall text-[28px] leading-none font-extrabold">Ekin</span><span class="block truncate text-sm text-leaf">{site.host}</span></span>
          <ChevronsUpDown class="!size-4 text-leaf" />
        </DropdownMenu.Trigger>
        <DropdownMenu.Portal>
          <DropdownMenu.Content align="start" sideOffset={6} class="float w-52 p-1.5">
            <DropdownMenu.Item class="menu" onSelect={() => go("start")}>Connect another site</DropdownMenu.Item>
            <DropdownMenu.Item class="menu" onSelect={() => go("")}>Back to the website</DropdownMenu.Item>
          </DropdownMenu.Content>
        </DropdownMenu.Portal>
      </DropdownMenu.Root>

      <nav class="nav flex @3xl:grid" aria-label={embedded ? "Demo" : "Main"}>
        {#each nav as n (n.id)}
          <button onclick={() => to(n.id)} aria-current={page === n.id ? "page" : undefined} class="item">
            <span>{n.label}</span>
            {#if n.id === "review" && waiting().length}<b><Count value={waiting().length} /></b>{/if}
          </button>
        {/each}
        <button class="item @3xl:!hidden" onclick={() => ask()}><span>New</span></button>
      </nav>

      <div class="mt-auto hidden gap-1.5 @3xl:grid">
        {#if !embedded}<button class="find" onclick={() => (finding = true)}>Find<kbd class="ml-auto font-sans">⌘K</kbd></button>{/if}
        <button class="btn btn-leaf" onclick={() => ask()}>New request</button>
      </div>
    </aside>

    <main class="relative grid min-h-0 min-w-0 flex-1 overflow-hidden">
      {#key page}
        <div class={["enter col-start-1 row-start-1 min-h-0 min-w-0", page !== "review" && "overflow-y-auto"]}>
          {#if page === "today"}<Today {open} />
          {:else if page === "review"}{#key target}<Review {embedded} start={target} />{/key}
          {:else if page === "pipelines"}<Pipelines />
          {:else if page === "site"}<Site {open} />
          {:else}
            <div class="page">
              <h1 class="t1">AI answers</h1>
              <p class="mt-1 mb-6 text-muted">Questions your buyers ask, and where each model names you in its answer.</p>
              <div class="overflow-hidden rounded-[0_40px_0_0] bg-surface"><Answers act={ask} /></div>
            </div>
          {/if}
        </div>
      {/key}
    </main>
  </div>
</div>

<Dialog.Root bind:open={asking}>
  <Dialog.Portal>
    <Dialog.Overlay class="veil fixed inset-0 z-50 bg-soil/70" />
    <Dialog.Content class="float fixed inset-x-0 top-[14vh] mx-auto w-[min(520px,calc(100%-24px))] p-5">
      <Dialog.Title class="font-tall text-4xl leading-none font-extrabold">What should Ekin make?</Dialog.Title>
      <Dialog.Description class="mt-1.5 mb-4 text-muted">You will review the draft before anything is published.</Dialog.Description>
      <form onsubmit={submit} class="grid gap-4">
        <textarea bind:value={idea} rows="3" class="field resize-none" aria-label="Idea" placeholder="Explain why deadlines feel far away until they do not"></textarea>
        <div class="flex flex-wrap items-center justify-between gap-3">
          <Segmented bind:value={kind} label="Format" options={[{ id: "Video", label: "Video" }, { id: "Short", label: "Short" }, { id: "Article", label: "Article" }]} />
          <div class="ml-auto flex gap-2"><Dialog.Close class="btn btn-plain">Cancel</Dialog.Close><button class="btn btn-need" disabled={!idea.trim()}>Start draft</button></div>
        </div>
      </form>
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>

<Dialog.Root bind:open={finding}>
  <Dialog.Portal>
    <Dialog.Overlay class="veil fixed inset-0 z-50 bg-soil/70" />
    <Dialog.Content class="float fixed inset-x-0 top-[14vh] mx-auto w-[min(560px,calc(100%-24px))] overflow-hidden">
      <Dialog.Title class="sr-only">Find</Dialog.Title>
      <Command.Root>
        <Command.Input class="h-13 w-full border-b-[3px] border-soil bg-transparent px-4 text-lg outline-none placeholder:text-muted" placeholder="Find a piece or a page" />
        <Command.List class="max-h-[46vh] overflow-y-auto p-1.5">
          <Command.Viewport>
            <Command.Empty class="px-3 py-8 text-center text-muted">Nothing matches that.</Command.Empty>
            <Command.Item class="menu" value="new request" onSelect={() => ask()}>New request</Command.Item>
            {#each nav as n}<Command.Item class="menu" value={n.label} onSelect={run(() => to(n.id))}>{n.label}</Command.Item>{/each}
            {#each pieces as p (p.id)}
              <Command.Item class="menu" value="{p.title} {p.id}" onSelect={run(() => open(p.id))}><Art art={p.art} class="h-6 w-8 shrink-0 rounded-[0_6px_0_0]" /><span class="truncate">{p.title}</span><span class="ml-auto text-[15px] text-muted">{p.status}</span></Command.Item>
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
    padding: 26px clamp(16px, 4cqw, 40px) 56px;
  }
  .enter {
    animation: grow 0.5s var(--grow);
  }
  :global(.menu) {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 10px;
    font-weight: 600;
    cursor: pointer;
    outline: none;
  }
  :global(.menu[data-highlighted]),
  :global(.menu[data-selected]) {
    background: var(--color-leaf);
  }
  .find {
    display: flex;
    height: 40px;
    align-items: center;
    font-weight: 600;
    color: var(--color-leaf);
  }
  .find:hover {
    color: #fff;
  }
  .item {
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: center;
    gap: 5px;
    height: 54px;
    font-family: var(--font-tall);
    font-weight: 700;
    font-size: 19px;
    white-space: nowrap;
    background: linear-gradient(var(--color-ground), var(--color-ground)) 0 100% / 100% 0% no-repeat;
    transition:
      background-size 0.42s var(--grow),
      color 0.16s;
  }
  .item:hover {
    background-size: 100% 8%;
  }
  .item[aria-current] {
    background-size: 100% 100%;
    color: var(--color-ink);
  }
  .item b {
    color: var(--color-need);
  }
  .item[aria-current] b {
    color: inherit;
  }
  @container (min-width: 48rem) {
    .item {
      justify-content: space-between;
      height: 42px;
      margin-inline: -16px;
      padding-inline: 16px;
      font-size: 27px;
    }
    .item[aria-current] {
      border-radius: 0 20px 0 0;
    }
  }
</style>
