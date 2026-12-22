<script lang="ts">
  import { fade, fly } from "svelte/transition";
  import Globe from "@lucide/svelte/icons/globe";
  import Check from "@lucide/svelte/icons/check";
  import ArrowLeft from "@lucide/svelte/icons/arrow-left";
  import Mark from "./ui/Mark.svelte";
  import Cover from "./ui/Cover.svelte";
  import Field from "./ui/Field.svelte";
  import { ui, days, draft, toast, type ArtName } from "./store.svelte";
  import { go } from "./router.svelte";
  import { ms } from "./motion";
  const site = ui.site || "northwind.example";
  let step = $state(0);
  let pages = $state(0);
  const found = ["/", "/pricing", "/blog", "/blog/why-later", "/guides/sleep", "/about"];
  const read = $derived(pages >= 48);
  $effect(() => {
    const t = setInterval(() => { if (pages < 48) pages += 2; else clearInterval(t); }, 90);
    return () => clearInterval(t);
  });
  const kinds: { id: string; text: string; about: string; art: ArtName }[] = [
    { id: "a video", text: "Videos", about: "Narrated, for YouTube", art: "later" },
    { id: "a few shorts", text: "Shorts", about: "Vertical, under a minute", art: "octopus" },
    { id: "an article", text: "Articles", about: "Published to your blog", art: "sleep" },
    { id: "site fixes", text: "Site fixes", about: "As pull requests", art: "fix" },
  ];
  let picked = $state(["a video", "an article"]);
  let on = $state([1, 3]);
  let time = $state("09:00");
  const flip = <T,>(list: T[], v: T) => (list.includes(v) ? list.filter((x) => x !== v) : [...list, v]);
  const and = (l: string[]) => (l.length < 2 ? (l[0] ?? "") : `${l.slice(0, -1).join(", ")} and ${l.at(-1)}`);
  const made = $derived(and(kinds.filter((k) => picked.includes(k.id)).map((k) => k.id)));
  const when = $derived(and(on.toSorted().map((d) => days[d]!)));
  function finish() {
    const kind = picked.includes("a video") ? "Video" : picked.includes("an article") ? "Article" : picked.includes("a few shorts") ? "Short" : "Site fix";
    draft(kind === "Site fix" ? "Repair one broken link" : "A first piece for your site", kind, "Your first pipeline");
    ui.approvals++;
    go("app/review");
    toast("Your first draft is under way");
  }
</script>

<main class="grid min-h-dvh lg:grid-cols-[1fr_1.35fr]">
  <aside class="relative flex flex-col overflow-hidden bg-sky p-6 text-sky-ink max-lg:pb-24 md:p-9">
    <Field gusts={step + (read ? 1 : 0)} class="absolute inset-x-0 bottom-0 h-[46%] w-full max-lg:h-20" />
    <a href="#/" class="flex w-fit items-center gap-2.5 text-[17px] font-semibold tracking-[-0.025em]"><Mark />Ekin</a>
    <div class="mt-8 flex h-[54px] w-full max-w-[440px] items-center gap-2.5 rounded-[17px] bg-white px-4 text-navy lg:mt-[18vh]" style="view-transition-name:site;box-shadow:0 0 0 1px rgb(10 25 54/.1),0 6px 20px rgb(10 25 54/.1)">
      <Globe class="text-[#51648a]" /><span class="min-w-0 flex-1 truncate text-base">{site}</span>
      {#if read}<span class="grid size-6 place-items-center rounded-full bg-corn" in:fly={{ y: 6, duration: ms(300) }}><Check class="size-4" strokeWidth={2.6} /></span>{:else}<span class="spinner"></span>{/if}
    </div>
    <p class="mt-3 pl-4 text-[15px]" aria-live="polite">{#if read}48 pages read{:else}Reading page <span class="num">{pages}</span>{/if}</p>
    <ul class="mt-3 pl-4 font-mono text-[13px] text-sky-muted max-lg:hidden">{#each found.slice(0, Math.ceil(pages / 8)) as f (f)}<li class="leading-6" in:fly={{ y: 8, duration: ms(300) }}>{f}</li>{/each}</ul>
  </aside>

  <section class="flex flex-col justify-center px-5 py-12 md:px-16">
    <div class="mx-auto w-full max-w-[620px]">
      <div class="grid">
        {#key step}
          <div class="col-start-1 row-start-1" in:fly={{ x: 36, duration: ms(480) }} out:fade={{ duration: 90 }}>
            {#if step === 0}
              <h1 class="headline outline-none" tabindex="-1" data-page-heading>What should it make?</h1>
              <p class="mt-3 mb-8 text-[17px] text-muted">Pick any. You can add more pipelines later.</p>
              <div class="grid grid-cols-2 gap-3">
                {#each kinds as k}
                  <button class="kind" aria-pressed={picked.includes(k.id)} onclick={() => (picked = flip(picked, k.id))}>
                    <Cover art={k.art} class="h-28 w-full rounded-[11px]" />
                    <span class="block px-1.5 pt-3 pb-1 text-left"><span class="block font-semibold">{k.text}</span><span class="block text-[13.5px] text-muted">{k.about}</span></span>
                    <span class="tick"><Check class="size-4" strokeWidth={2.8} /></span>
                  </button>
                {/each}
              </div>
            {:else}
              <h1 class="headline">When should drafts arrive?</h1>
              <p class="mt-3 mb-8 text-[17px] text-muted">They wait for you. A late review never publishes anything.</p>
              <div class="flex justify-between gap-1.5" role="group" aria-label="Days">
                {#each days as d, i}<button class="day" aria-pressed={on.includes(i)} aria-label={d} onclick={() => (on = flip(on, i))}>{d.slice(0, 3)}</button>{/each}
              </div>
              <label class="mt-6 flex items-center justify-between rounded-[14px] bg-fill py-2 pr-2 pl-4 font-medium">Time<input type="time" class="input num w-[130px]" bind:value={time} /></label>
              <p class="mt-8 border-t border-line pt-6 text-xl leading-snug" aria-live="polite">{#if on.length}Every {when} at {time}, Ekin drafts {made}. <span class="text-muted">Nothing goes out until you approve it.</span>{:else}<span class="text-muted">Pick at least one day.</span>{/if}</p>
            {/if}
          </div>
        {/key}
      </div>
      <div class="mt-9 flex items-center justify-between">
        <button class="btn btn-bare btn-lg -ml-5" onclick={() => (step ? step-- : go(""))}><ArrowLeft />Back</button>
        {#if step === 0}<button class="btn btn-corn btn-lg" disabled={!picked.length} onclick={() => step++}>Choose the days</button>
        {:else}<button class="btn btn-corn btn-lg" disabled={!on.length || !time} onclick={finish}>Draft the first one</button>{/if}
      </div>
    </div>
  </section>
</main>

<style>
  .kind {
    position: relative;
    display: flex;
    flex-direction: column;
    padding: 7px;
    border-radius: 18px;
    background: var(--c-surface);
    box-shadow: 0 0 0 1px var(--c-line);
    transition:
      box-shadow 0.18s,
      scale var(--move) var(--spring);
  }
  .kind:hover {
    box-shadow: 0 0 0 1px var(--c-muted);
  }
  .kind:active {
    scale: 0.98;
  }
  .kind[aria-pressed="true"] {
    box-shadow: 0 0 0 2.5px var(--c-corn);
  }
  .tick {
    position: absolute;
    top: 14px;
    right: 14px;
    display: grid;
    place-items: center;
    width: 26px;
    height: 26px;
    border-radius: 50%;
    background: #7eaee9;
    color: #0a1936;
    scale: 0;
    transition: scale var(--move) var(--spring);
  }
  [aria-pressed="true"] > .tick {
    scale: 1;
  }
  .day {
    flex: 1;
    height: 62px;
    border-radius: 14px;
    background: var(--c-fill);
    font-weight: 550;
    transition:
      background-color 0.18s,
      color 0.18s,
      scale var(--move) var(--spring);
  }
  .day:hover {
    background: var(--c-press);
  }
  .day:active {
    scale: 0.92;
  }
  .day[aria-pressed="true"] {
    background: var(--c-corn);
    color: #0a1936;
  }
</style>
