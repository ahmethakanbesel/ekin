<script>
  import { Dialog, Popover } from "bits-ui";
  import {
    LayoutDashboard,
    Layers,
    Workflow,
    CalendarDays,
    ChevronDown,
    Plus,
    ArrowRight,
    Search,
    Video,
    FileText,
    Check,
    Globe,
    ScanSearch,
    ChevronRight,
    X,
    LoaderCircle,
  } from "@lucide/svelte";
  import logo from "../../brand/icon.svg";
  import Performance from "./Performance.svelte";
  const pages = ["Overview", "Stories", "Pipelines"];
  const tabs = [LayoutDashboard, Layers, Workflow];
  const pipelines = ["Engineering deep dives", "Growth insights", "AI weekly"];
  let stories = $state(
    [
      {
        title: "How vector search works under the hood",
        copy: "A search for “rain jacket” can find a waterproof shell without matching a single word. Follow one query from its embedding to its nearest neighbors.",
        duration: "6:24",
        time: "8 min ago",
        pipe: 0,
      },
      {
        title: "The hidden cost of slow page loads",
        copy: "A one-second delay can hide in an otherwise healthy dashboard. Break down load times by device to see which readers experience it.",
        time: "24 min ago",
        pipe: 1,
      },
      {
        title: "Building AI agents that work together",
        copy: "What happens when two agents edit the same file? We walk through a shared task queue and show how to keep their changes separate.",
        duration: "8:12",
        time: "1 hr ago",
        pipe: 2,
      },
    ].map((s, id) => ({ ...s, id, status: "Needs review" })),
  );
  let page = $state(0),
    days = $state(30),
    menu = $state(false),
    modal = $state(""),
    item = $state(null),
    query = $state(""),
    idea = $state(""),
    video = $state(false);
  let waiting = $derived(stories.filter((s) => s.status === "Needs review"));
  let activity = $state([
    [
      LoaderCircle,
      "Rendering video",
      "Building a data pipeline",
      "Now",
      "#426fff",
    ],
    [Video, "Video ready for review", stories[0].title, "8m", "#845de5"],
    [FileText, "Article ready for review", stories[1].title, "24m", "#e18b21"],
    [Globe, "Published article", "Why search intent matters", "2h", "#159a72"],
    [ScanSearch, "Site audit complete", "124 pages checked", "4h", "#64748b"],
  ]);
  function inspect(s) {
    item = s;
    modal = "story";
  }
  function create(e) {
    e.preventDefault();
    if (!idea.trim()) return;
    stories.unshift({
      id: stories.length,
      title: idea.trim(),
      copy: "Saved as a local idea for this session.",
      time: "Just now",
      duration: video ? "Video" : "",
      status: "Idea",
    });
    idea = "";
    video = false;
    page = 1;
    modal = "";
  }
  function decide(status) {
    item.status = status;
    activity = [[Check, status, item.title, "Now", "#158865"], ...activity];
    modal = "";
  }
</script>

<header class="border-b border-zinc-200/80 bg-white">
  <div
    class="wrap flex items-center justify-between flex-wrap min-h-18 gap-2 max-sm:py-3"
  >
    <div
      class="flex items-center gap-2 text-[23px] font-semibold tracking-tight"
    >
      <img src={logo} width="32" alt="" />Ekin
    </div>
    <nav class="flex relative max-sm:order-last max-sm:w-full">
      <div
        class="slider"
        style:transform={"translateX(" + page * 100 + "%)"}
      ></div>
      {#each tabs as Icon, i}
        <button
          aria-current={page === i ? "page" : undefined}
          onclick={() => (page = i)}
        >
          <Icon />{pages[i]}
        </button>
      {/each}
    </nav>
    <div class="flex gap-5 items-center">
      <button
        aria-label="Search stories"
        onclick={() => {
          query = "";
          modal = "Search stories";
        }}
      >
        <Search />
      </button>
      <span
        class="rounded-full bg-[#e3eaff] text-[#365697] font-semibold size-8 grid place-items-center text-xs"
      >
        HA
      </span>
    </div>
  </div>
</header>
<main class="wrap pb-14">
  <div class="flex items-center justify-between mt-10 mb-6 gap-3 flex-wrap">
    <h1 class="mr-auto text-[32px] font-semibold tracking-[-.045em]">
      {pages[page]}
    </h1>
    {#if page === 0}
      <Popover.Root bind:open={menu}>
        <Popover.Trigger class="btn">
          <CalendarDays />Last {days} days<ChevronDown />
        </Popover.Trigger>
        <Popover.Portal>
          <Popover.Content
            align="end"
            sideOffset={6}
            class="panel float p-1 shadow-lg"
          >
            {#each [7, 14, 30] as n}<button
                class="flex items-center justify-between hover:bg-zinc-100 p-2 rounded-lg w-40"
                onclick={() => {
                  days = n;
                  menu = false;
                }}
              >
                Last {n} days{#if days === n}<Check />{/if}
              </button>{/each}
          </Popover.Content>
        </Popover.Portal>
      </Popover.Root>
    {/if}
    <button class="btn dark" onclick={() => (modal = "New story")}>
      <Plus />New story
    </button>
  </div>
  {#key page}
    <div class="float">
      {#if page === 0}
        <div class="grid lg:grid-cols-[1.95fr_1fr] gap-5">
          <Performance {days} />
          <section class="panel p-6">
            <div class="flex items-center justify-between mb-6">
              <h2>Agent activity</h2>
              <button
                aria-label="All activity"
                onclick={() => (modal = "Agent activity")}
              >
                <ArrowRight />
              </button>
            </div>
            {@render feed(4)}
          </section>
        </div>
        <div class="flex items-center mt-10 mb-5 gap-3">
          <h2 class="!text-[22px]">Needs review</h2>
          <span class="rounded-lg bg-blue-50 text-blue-600 font-semibold px-2">
            {waiting.length}
          </span>
          <button
            class="ml-auto flex items-center gap-2 text-zinc-600"
            onclick={() => (page = 1)}
          >
            All stories <ArrowRight />
          </button>
        </div>
      {/if}
      {#if page === 2}
        {#each pipelines as pipe, i}
          <section class="panel p-6 mb-4">
            <h2>{pipe}</h2>
            <p>Weekly · {["Monday", "Wednesday", "Friday"][i]} at 09:00</p>
            {#each stories.filter((s) => s.pipe === i) as s}<button
                class="flex items-center text-blue-600 mt-4"
                onclick={() => inspect(s)}
              >
                {s.title}<ChevronRight />
              </button>{/each}
          </section>
        {/each}
      {:else}
        <div class="grid sm:grid-cols-2 lg:grid-cols-3 gap-5">
          {#each page === 0 ? waiting : stories as story (story.id)}
            <button
              class="story panel text-left overflow-hidden"
              onclick={() => inspect(story)}
            >
              {@render cover(story)}
              <div class="p-5">
                <div
                  class="flex items-center gap-2 text-[13px] text-zinc-500 mb-2"
                >
                  {#if story.duration}<Video />Video{:else}<FileText
                    />Article{/if} · {page === 0
                    ? story.time
                    : story.status}<ChevronRight class="ml-auto" />
                </div>
                <h3>{story.title}</h3>
              </div>
            </button>
          {:else}<p>All caught up. No drafts need review.</p>{/each}
        </div>
      {/if}
    </div>
  {/key}
</main>

{#snippet cover(s)}
  <div class="relative overflow-hidden">
    <canvas
      class="w-full aspect-[2.22] object-cover"
      {@attach (canvas) => window.paint(canvas, s.id)}
    ></canvas>
    {#if s.duration && s.duration !== "Video"}<span
        class="absolute bottom-3 right-3 rounded-md text-xs bg-black/65 backdrop-blur text-white px-2 py-1"
      >
        {s.duration}
      </span>{/if}
  </div>
{/snippet}
{#snippet feed(limit)}
  <div class="grid gap-6">
    {#each activity.slice(0, limit) as [Icon, title, detail, time, color]}
      <div class="flex gap-3 relative event">
        <span
          style:color
          style:background={color + "13"}
          class="size-9 grid place-items-center rounded-full shrink-0"
        >
          <Icon />
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex gap-2">
            {title}<span class="ml-auto text-xs text-zinc-500 font-normal">
              {time}
            </span>
          </div>
          <p class={{ truncate: limit === 4 }}>{detail}</p>
        </div>
      </div>
    {/each}
  </div>
{/snippet}
<Dialog.Root
  open={!!modal}
  onOpenChange={(open) => {
    if (!open) modal = "";
  }}
>
  <Dialog.Portal>
    <Dialog.Overlay
      class="fixed inset-0 bg-zinc-950/20 backdrop-blur-sm float"
    />
    <Dialog.Content
      class="panel float fixed inset-0 m-auto w-[min(92%,480px)] h-fit max-h-[90dvh] overflow-auto p-6"
    >
      <div class="flex items-start justify-between mb-5 gap-4">
        <Dialog.Title class="text-xl font-semibold">
          {modal === "story" ? item.title : modal}
        </Dialog.Title><Dialog.Close aria-label="Close"><X /></Dialog.Close>
      </div>
      {#if modal === "story"}
        {@render cover(item)}
        <p class="my-4">{item.status} · {pipelines[item.pipe] ?? "Manual"}</p>
        {item.copy}
        {#if item.status === "Needs review"}
          <div class="flex justify-end gap-2 mt-6">
            <button class="btn" onclick={() => decide("Revision requested")}>
              Request revision
            </button><button
              class="btn dark"
              onclick={() => decide("Approved")}
            >
              <Check />Approve
            </button>
          </div>
        {/if}
      {:else if modal === "Agent activity"}
        {@render feed(activity.length)}
      {:else if modal === "New story"}
        <form onsubmit={create}>
          <input
            required
            placeholder="Story idea"
            aria-label="Story idea"
            bind:value={idea}
          />
          <div class="flex gap-2 mt-5 flex-wrap">
            <button
              type="button"
              class={["btn", { chosen: !video }]}
              onclick={() => (video = false)}
            >
              Article
            </button><button
              type="button"
              class={["btn", { chosen: video }]}
              onclick={() => (video = true)}
            >
              Video
            </button><button class="btn dark ml-auto" disabled={!idea.trim()}>
              Save idea
            </button>
          </div>
        </form>
      {:else if modal === "Search stories"}
        <input
          type="search"
          placeholder="Search by title"
          aria-label="Title"
          bind:value={query}
        />
        {#each stories.filter((s) => s.title
            .toLowerCase()
            .includes(query.toLowerCase())) as s}
          <button
            class="block p-3 text-left hover:text-blue-600"
            onclick={() => inspect(s)}
          >
            {s.title}
          </button>
        {:else}<p class="p-3">No matching stories</p>{/each}
      {/if}
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>
