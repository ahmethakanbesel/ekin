<script lang="ts">
  import { DropdownMenu } from "bits-ui";
  import Inbox from "@lucide/svelte/icons/inbox";
  import CalendarDays from "@lucide/svelte/icons/calendar-days";
  import Repeat from "@lucide/svelte/icons/repeat-2";
  import Globe from "@lucide/svelte/icons/globe";
  import Quote from "@lucide/svelte/icons/message-square-quote";
  import Search from "@lucide/svelte/icons/search";
  import Plus from "@lucide/svelte/icons/plus";
  import ChevronsUpDown from "@lucide/svelte/icons/chevrons-up-down";
  import Sun from "@lucide/svelte/icons/sun-medium";
  import Moon from "@lucide/svelte/icons/moon";
  import Home from "@lucide/svelte/icons/arrow-left";
  import Mark from "../ui/Mark.svelte";
  import Count from "../ui/Count.svelte";
  import Review from "./Review.svelte";
  import Calendar from "./Calendar.svelte";
  import Pipelines from "./Pipelines.svelte";
  import Site from "./Site.svelte";
  import Answers from "./Answers.svelte";
  import Find from "./Find.svelte";
  import Request from "./Request.svelte";
  import { waiting, ui } from "../store.svelte";
  import { flyTo } from "../motion";
  import { go } from "../router.svelte";

  /** `full` is the app on its own page; without it, the same app sits inside the landing page. */
  let { view, onview, full = false }: { view: string; onview: (v: string) => void; full?: boolean } = $props();
  const nav = [
    { id: "review", text: "Review", icon: Inbox },
    { id: "calendar", text: "Calendar", icon: CalendarDays },
    { id: "pipelines", text: "Pipelines", icon: Repeat },
    { id: "site", text: "Site", icon: Globe },
    { id: "answers", text: "AI answers", icon: Quote },
  ];
  let list = $state<HTMLElement>();
  let box = $state<{ x: number; y: number; w: number; h: number }>();
  let finding = $state(false);
  let asking = $state(false);
  const need = $derived(waiting().length);

  function measure() {
    const on = list?.querySelector<HTMLElement>('[aria-current="page"]');
    if (on) box = { x: on.offsetLeft, y: on.offsetTop, w: on.offsetWidth, h: on.offsetHeight };
  }
  $effect(() => {
    void view;
    if (!list) return;
    measure();
    const ro = new ResizeObserver(measure);
    ro.observe(list);
    return () => ro.disconnect();
  });
  const toCalendar = (from: Element | null) => flyTo(from, list?.querySelector('[data-nav="calendar"]'));
  function open(id: string) {
    ui.current = id;
    onview("review");
  }
  function theme() {
    const root = document.documentElement;
    const dark = root.dataset.theme ? root.dataset.theme === "dark" : matchMedia("(prefers-color-scheme: dark)").matches;
    root.dataset.theme = dark ? "light" : "dark";
    localStorage.setItem("ekin-theme", root.dataset.theme);
  }
  function key(e: KeyboardEvent) {
    if (full && e.key.toLowerCase() === "k" && (e.metaKey || e.ctrlKey)) {
      e.preventDefault();
      finding = !finding;
    }
  }
</script>

<svelte:window onkeydown={key} />

<div class="shell @container/shell h-full bg-surface text-ink">
  <div class="flex h-full flex-col-reverse @3xl/shell:flex-row">
    <div class="side flex shrink-0 border-line @max-3xl/shell:border-t @3xl/shell:w-[212px] @3xl/shell:flex-col @3xl/shell:border-r @3xl/shell:p-3">
      <DropdownMenu.Root>
        <DropdownMenu.Trigger class="mb-4 hidden items-center gap-2.5 rounded-xl p-1.5 text-left transition-colors hover:bg-press @3xl/shell:flex">
          <Mark size={30} />
          <span class="min-w-0 flex-1 leading-tight"><span class="block text-[14px] font-semibold">Northwind</span><span class="block truncate text-[12px] text-muted">Sample workspace</span></span>
          <ChevronsUpDown class="text-muted" />
        </DropdownMenu.Trigger>
        <DropdownMenu.Portal>
          <DropdownMenu.Content class="float menu" align="start" sideOffset={6}>
            <DropdownMenu.Item class="menu-item" onSelect={theme}><Sun class="dark-only" /><Moon class="light-only" />Switch light and dark</DropdownMenu.Item>
            <DropdownMenu.Item class="menu-item" onSelect={() => go("start")}><Plus />Add a workspace</DropdownMenu.Item>
            {#if full}<DropdownMenu.Item class="menu-item" onSelect={() => go("")}><Home />Back to the website</DropdownMenu.Item>{/if}
          </DropdownMenu.Content>
        </DropdownMenu.Portal>
      </DropdownMenu.Root>

      <nav bind:this={list} class="relative flex flex-1 gap-0.5 @max-3xl/shell:justify-around @max-3xl/shell:p-1.5 @3xl/shell:flex-col" aria-label="Workspace">
        {#if box}<span class="here" style="translate:{box.x}px {box.y}px;width:{box.w}px;height:{box.h}px"></span>{/if}
        {#each nav as n (n.id)}
          <button class="relative flex items-center gap-2.5 rounded-[10px] text-[14px] font-medium text-muted transition-colors hover:text-ink aria-[current]:text-ink @max-3xl/shell:flex-col @max-3xl/shell:gap-0.5 @max-3xl/shell:px-2 @max-3xl/shell:py-1.5 @max-3xl/shell:text-[11px] @3xl/shell:h-9 @3xl/shell:px-2.5" data-nav={n.id} aria-current={view === n.id ? "page" : undefined} onclick={() => onview(n.id)}>
            <n.icon />{n.text}
            {#if n.id === "review" && need}<span class="grid h-5 min-w-5 place-items-center rounded-full bg-corn px-1.5 text-[12px] font-semibold text-navy @max-3xl/shell:absolute @max-3xl/shell:-top-0.5 @max-3xl/shell:right-0 @3xl/shell:ml-auto"><Count value={need} /></span>{/if}
          </button>
        {/each}
      </nav>
      <div class="hidden flex-col gap-1.5 @3xl/shell:flex">
        <button class="btn btn-bare justify-start px-2.5 font-medium text-muted" onclick={() => (finding = true)}><Search />Find{#if full}<kbd class="ml-auto font-sans text-[12px]">⌘K</kbd>{/if}</button>
        <button class="btn btn-ink" onclick={() => (asking = true)}><Plus />New request</button>
      </div>
    </div>

    <div class="relative min-h-0 min-w-0 flex-1">
      {#key view}
        <div class="view absolute inset-0">
          {#if view === "calendar"}<Calendar {open} />
          {:else if view === "pipelines"}<Pipelines />
          {:else if view === "site"}<Site />
          {:else if view === "answers"}<Answers />
          {:else}<Review {toCalendar} {full} />{/if}
        </div>
      {/key}
    </div>
  </div>
</div>
<Find bind:open={finding} {onview} show={open} request={() => (asking = true)} />
<Request bind:open={asking} />

<style>
  .side {
    background: light-dark(#f8f6f3, #151412);
  }
  .here {
    position: absolute;
    left: 0;
    top: 0;
    border-radius: 10px;
    background: light-dark(#fff, #2b2925);
    box-shadow: var(--sh-control);
    transition:
      translate var(--move) var(--spring),
      width var(--move) var(--settle);
  }
  @media (prefers-reduced-motion: no-preference) {
    .view {
      animation: rise 0.42s var(--settle);
    }
  }
  @keyframes rise {
    from {
      opacity: 0;
      translate: 0 8px;
    }
  }
  :global(:root:not([data-theme="dark"]) .dark-only) {
    display: none;
  }
  :global([data-theme="dark"] .light-only) {
    display: none;
  }
</style>
