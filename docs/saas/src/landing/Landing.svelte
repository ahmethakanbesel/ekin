<script lang="ts">
  import { Accordion } from "bits-ui";
  import Mark from "../ui/Mark.svelte";
  import SiteField from "../ui/SiteField.svelte";
  import Segmented from "../ui/Segmented.svelte";
  import Shell from "../app/Shell.svelte";
  import Results from "../app/Results.svelte";
  import Week from "../app/Week.svelte";
  import Answers from "../app/Answers.svelte";
  import Life from "./Life.svelte";
  import Field from "../ui/Field.svelte";
  import { go } from "../router.svelte";
  import { decide, request } from "../store.svelte";

  let fixed = $state<"before" | "after">("before");
  const jump = (id: string) => (e: MouseEvent) => {
    e.preventDefault();
    document.getElementById(id)?.scrollIntoView({ behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "instant" : "smooth" });
  };
  const questions = [
    { q: "Can anything go out without me?", a: "No. Every video, article and code change stops in review until someone on your team approves it." },
    { q: "Do I have to move my website?", a: "No. Your site stays where it is. Articles and fixes arrive in your own repository as a commit or a pull request." },
    { q: "What happens when I ask for changes?", a: "The agent writes a new revision from your note and returns it to review. Earlier revisions and notes stay with the piece." },
    { q: "Which languages can it write in?", a: "English and Turkish. Each pipeline has its own language, and an article can be translated into the other one." },
    { q: "How do I know a fix worked?", a: "A finding closes only after the next crawl confirms it. Search numbers are shown before and after each published change." },
  ];
</script>

<main>
  <section class="hero" aria-labelledby="hero-title">
    <header class="wrap relative z-2 flex h-18 items-center gap-6">
      <a href="#/" class="mr-auto flex items-center gap-1.5 font-tall text-4xl leading-none font-extrabold"><Mark size={36} />Ekin</a>
      <nav class="hidden gap-6 text-lg font-bold md:flex" aria-label="Page">
        {#each [["how", "How it grows"], ["site", "Site fixes"], ["answers", "AI answers"], ["questions", "Questions"]] as [id, label]}<a class="link" href="#{id}" onclick={jump(id!)}>{label}</a>{/each}
      </nav>
      <button class="btn btn-soil" onclick={() => go("app/today")}>Open the demo</button>
    </header>

    <div class="soil" aria-hidden="true"></div>
    <div class="wrap scene">
      <h1 id="hero-title">Nothing crosses the line without you.</h1>
      <div class="offer on-soil">
        <p>Ekin drafts videos, articles and site fixes on a schedule. Each one stops at this line until you approve it.</p>
        <SiteField id="site-hero" />
      </div>
      <div class="plot"><Field act={(p) => decide(p, "Ready")} verb="Approve" most={5} /></div>
    </div>
  </section>

  <section class="desk" aria-labelledby="desk-title">
    <div class="wrap pt-20 pb-10 md:pt-28">
      <h2 id="desk-title" class="display">Look closely, then decide.</h2>
      <p class="lede mt-4">This is the app, running here on sample drafts. Play the video, pin a note to a second, send it back or let it through.</p>
    </div>
    <div class="window"><Shell embedded /></div>
  </section>

  <Life />

  <section id="site" class="bg-leaf" aria-labelledby="site-title">
    <div class="wrap grid grid-cols-1 items-end gap-10 py-20 md:grid-cols-[1fr_1.15fr] md:gap-16 md:py-28">
      <div>
        <h2 id="site-title" class="display">It weeds the site, too.</h2>
        <p class="mt-5 max-w-[46ch] text-xl">Ekin crawls your pages, finds what holds them back and writes the fix as a change to your code. You read the difference and approve the pull request.</p>
      </div>
      <div class="rounded-[0_72px_0_0] bg-surface p-6 md:p-10">
        <div class="mb-7 flex flex-wrap items-end justify-between gap-3 pr-8"><span class="text-lg font-bold">In search results</span><Segmented bind:value={fixed} label="Search results" options={[{ id: "before", label: "Before" }, { id: "after", label: "After the fix" }]} /></div>
        <Results fixed={fixed === "after"} />
      </div>
    </div>
  </section>

  <section class="wrap py-20 md:py-28" aria-labelledby="week-title">
    <h2 id="week-title" class="display">Plant once. Harvest weekly.</h2>
    <p class="lede mt-4 mb-10">Each pipeline has a subject, a format and a time. Pause one and its slots turn to outlines. Run it again and they fill back in.</p>
    <Week />
  </section>

  <section id="answers" class="on-soil bg-soil text-white" aria-labelledby="answers-title">
    <div class="wrap py-20 md:py-28">
      <h2 id="answers-title" class="display max-w-[14ch]">Find the bare patches.</h2>
      <p class="mt-4 mb-10 max-w-[52ch] text-xl text-leaf">Ekin asks several AI models what your buyers would ask, and records where you are named. The gaps become the next drafts.</p>
      <div style:--head="var(--color-leaf)" style:--head-ink="var(--color-ink)" class="overflow-hidden rounded-[0_72px_0_0] bg-surface text-ink"><Answers act={(p) => request(p, "Article")} /></div>
      <p class="mt-4 text-leaf">Sample questions and results.</p>
    </div>
  </section>

  <section id="questions" class="wrap grid grid-cols-1 gap-8 py-20 md:grid-cols-[1fr_1.5fr] md:gap-16 md:py-28" aria-labelledby="questions-title">
    <h2 id="questions-title" class="display">Before you hand it your site</h2>
    <Accordion.Root type="single" value="0">
      {#each questions as { q, a }, i}
        <Accordion.Item value={String(i)} class="border-b-2 border-soil">
          <Accordion.Header level={3}>
            <Accordion.Trigger class="faq w-full py-3.5 pr-8 pl-4 text-left font-tall text-[28px] leading-none font-extrabold">{q}</Accordion.Trigger>
          </Accordion.Header>
          <Accordion.Content class="fold overflow-hidden"><p class="max-w-[58ch] px-4 pt-3 pb-6 text-lg">{a}</p></Accordion.Content>
        </Accordion.Item>
      {/each}
    </Accordion.Root>
  </section>

  <section class="close" aria-labelledby="close-title">
    <div class="wrap"><h2 id="close-title">Your site, in&nbsp;full&nbsp;growth.</h2></div>
    <div class="on-soil bg-soil text-white">
      <div class="wrap grid grid-cols-1 items-center gap-6 py-12 md:grid-cols-2">
        <SiteField id="site-close" />
        <p class="max-w-[40ch] text-xl md:justify-self-end">Plant your address. Ekin starts below the line, and you decide what comes up.</p>
      </div>
      <footer class="wrap flex flex-wrap items-center justify-between gap-4 pb-8 font-semibold text-leaf">
        <span class="flex items-center gap-1.5"><Mark size={22} />Ekin</span>
        <span>Content that keeps growing.</span>
      </footer>
    </div>
  </section>
</main>

<style>
  .hero {
    --line: 268px;
    --foot: 28px;
    position: relative;
    background: var(--color-sky);
    overflow: hidden;
  }
  .soil {
    position: absolute;
    inset: auto 0 0;
    height: calc(var(--line) + var(--foot));
    background: var(--color-soil);
    border-top: 5px solid var(--color-need);
  }
  .scene {
    position: relative;
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    grid-template-rows: 1fr calc(var(--line) + var(--foot));
    column-gap: 48px;
    height: max(620px, calc(100svh - 72px));
  }
  h1 {
    align-self: end;
    padding-bottom: 28px;
    font-size: clamp(3.8rem, 8.6vw, 8.4rem);
    line-height: 0.82;
    letter-spacing: -0.015em;
  }
  .offer {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    align-content: center;
    gap: 22px;
    padding-bottom: 10px;
    color: #fff;
  }
  .offer p {
    max-width: 44ch;
    font-size: 21px;
    line-height: 1.35;
  }
  .plot {
    grid-area: 1 / 2 / 3 / 3;
    padding: 12px 0 var(--foot);
  }
  .link {
    padding-block: 4px;
    background: linear-gradient(var(--color-leaf), var(--color-leaf)) 0 100% / 100% 0% no-repeat;
    transition: background-size 0.3s var(--grow);
  }
  .link:hover {
    background-size: 100% 100%;
  }
  .desk {
    background: var(--color-ground);
  }
  .window {
    width: min(1280px, 100% - 40px);
    height: 680px;
    margin-inline: auto;
    overflow: hidden;
    border-radius: 0 72px 0 0;
    border-bottom: 5px solid var(--color-need);
    background: var(--color-sunk);
    isolation: isolate;
  }
  .close {
    background: var(--color-sky);
  }
  .close h2 {
    padding-top: 120px;
    font-size: clamp(4rem, 13.4vw, 12.6rem);
    line-height: 0.8;
    letter-spacing: -0.02em;
    padding-bottom: 0.24em;
  }
  :global(.faq) {
    border-radius: 0 20px 0 0;
    background: linear-gradient(var(--color-leaf), var(--color-leaf)) 0 100% / 100% 0% no-repeat;
    transition: background-size 0.4s var(--grow);
  }
  :global(.faq:hover) {
    background-size: 100% 10%;
  }
  :global(.faq[data-state="open"]) {
    background-size: 100% 100%;
  }
  :global(.fold[data-state="open"]) {
    animation: unfold 0.42s var(--grow);
  }
  :global(.fold[data-state="closed"]) {
    animation: unfold 0.24s ease-in reverse;
  }
  @keyframes -global-unfold {
    from {
      height: 0;
    }
    to {
      height: var(--bits-accordion-content-height);
    }
  }
  @media (max-width: 860px) {
    .hero {
      --line: 210px;
      --foot: 16px;
    }
    .soil {
      height: calc(var(--line) + var(--foot) + 262px);
    }
    .scene {
      grid-template-columns: minmax(0, 1fr);
      grid-template-rows: auto 420px auto;
      height: auto;
    }
    h1 {
      padding-block: 20px 24px;
    }
    .plot {
      grid-area: 2 / 1;
      padding: 0;
    }
    .plot :global(li:nth-child(n + 5)) {
      display: none;
    }
    .plot :global(.stand) {
      --n: 4 !important;
    }
    .offer {
      grid-area: 3 / 1;
      height: 278px;
      padding: 0;
    }
    .offer p {
      font-size: 18px;
    }
  }
</style>
