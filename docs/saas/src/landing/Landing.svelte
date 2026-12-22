<script lang="ts">
  import { Accordion } from "bits-ui";
  import Plus from "@lucide/svelte/icons/plus";
  import Mark from "../ui/Mark.svelte";
  import SiteField from "../ui/SiteField.svelte";
  import Segmented from "../ui/Segmented.svelte";
  import Shell from "../app/Shell.svelte";
  import Results from "../app/Results.svelte";
  import Week from "../app/Week.svelte";
  import Answers from "../app/Answers.svelte";
  import Life from "./Life.svelte";
  import { go } from "../router.svelte";
  import { request } from "../store.svelte";

  let y = $state(0);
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

<svelte:window bind:scrollY={y} />

<header class={["head", { stuck: y > 12 }]}>
  <div class="wrap flex h-16 items-center gap-1">
    <a href="#/" class="mr-auto flex items-center gap-2 text-xl font-bold tracking-[-0.02em]"><Mark size={28} />Ekin</a>
    <nav class="hidden gap-1 md:flex" aria-label="Page">
      {#each [["how", "How it works"], ["site", "Site fixes"], ["answers", "AI answers"], ["questions", "Questions"]] as [id, label]}<a class="btn btn-ghost !font-medium" href="#{id}" onclick={jump(id!)}>{label}</a>{/each}
    </nav>
    <button class="btn btn-plain ml-2" onclick={() => go("app/today")}>Open the demo</button>
  </div>
</header>

<main>
  <section class="hero pt-12 text-center md:pt-16" aria-labelledby="hero-title">
    <div class="wrap">
      <h1 id="hero-title" class="rise mx-auto max-w-[920px] text-[clamp(2.4rem,5.6vw,4.5rem)] leading-[1.02] tracking-[-0.035em]">Your site keeps growing. You approve every piece.</h1>
      <p class="rise lede mx-auto mt-5 mb-7" style:--d="60ms">Ekin drafts videos, articles and site fixes on a schedule, then holds each one for your review.</p>
      <div class="rise flex justify-center" style:--d="120ms"><SiteField id="site-hero" named /></div>
    </div>
    <div class="window rise" style:--d="200ms"><Shell embedded /></div>
    <p class="wrap mt-4 text-sm text-muted">This is the working product with sample drafts. Approve one.</p>
  </section>

  <Life />

  <section id="site" class="wrap py-20 md:py-28" aria-labelledby="site-title">
    <div class="grid items-center gap-10 md:grid-cols-[1.15fr_1fr] md:gap-16">
      <div class="card order-2 p-6 md:order-1 md:p-9">
        <div class="mb-7 flex items-center justify-between gap-3"><span class="font-semibold">In search results</span><Segmented bind:value={fixed} label="Search results" options={[{ id: "before", label: "Before" }, { id: "after", label: "After the fix" }]} /></div>
        <Results fixed={fixed === "after"} />
      </div>
      <div class="order-1 md:order-2">
        <h2 id="site-title" class="display">It mends the site while it fills it.</h2>
        <p class="lede mt-5">Ekin crawls your pages, finds what holds them back and writes the fix as a change to your code. You read the difference and approve the pull request.</p>
      </div>
    </div>
  </section>

  <section class="wrap py-20 md:py-28" aria-labelledby="week-title">
    <h2 id="week-title" class="display max-w-[16ch]">Set the rhythm once.</h2>
    <p class="lede mt-5 mb-10">Each pipeline has a subject, a format and a time. Pause one and its week clears. Turn it back on and it picks up where it left off.</p>
    <div class="card overflow-hidden"><Week /></div>
  </section>

  <section id="answers" class="py-20 md:py-28" aria-labelledby="answers-title">
    <div class="wrap">
      <div class="mb-10 grid items-end gap-5 md:grid-cols-2 md:gap-16">
        <h2 id="answers-title" class="display">Find the questions that leave you out.</h2>
        <p class="lede">Ekin asks several AI models what your buyers would ask, and records where you are named. The gaps become the next drafts.</p>
      </div>
      <div class="card overflow-hidden">
        <Answers act={(p) => { request(p, "Article"); }} />
      </div>
      <p class="mt-4 text-sm text-muted">Sample questions and results.</p>
    </div>
  </section>

  <section id="questions" class="wrap grid gap-8 py-20 md:grid-cols-[1fr_1.5fr] md:gap-16 md:py-28" aria-labelledby="questions-title">
    <h2 id="questions-title" class="display">Before you hand it your site</h2>
    <Accordion.Root type="single" value="0" class="border-t border-line">
      {#each questions as { q, a }, i}
        <Accordion.Item value={String(i)} class="border-b border-line">
          <Accordion.Header level={3}>
            <Accordion.Trigger class="faq flex w-full items-center justify-between gap-4 py-4.5 text-left text-lg font-semibold">{q}<Plus class="text-muted" /></Accordion.Trigger>
          </Accordion.Header>
          <Accordion.Content class="fold overflow-hidden"><p class="max-w-[58ch] pb-6 text-base text-muted">{a}</p></Accordion.Content>
        </Accordion.Item>
      {/each}
    </Accordion.Root>
  </section>

  <section class="bg-blue text-white" aria-labelledby="close-title">
    <div class="wrap grid grid-cols-1 gap-10 py-20 md:grid-cols-[1.2fr_1fr] md:items-end md:py-28">
      <h2 id="close-title" class="text-[clamp(2.4rem,5.4vw,4.25rem)] leading-[1.02] tracking-[-0.035em]">Give it your site. Keep the last word.</h2>
      <div class="flex md:justify-end"><SiteField id="site-close" onblue /></div>
    </div>
    <footer class="wrap flex flex-wrap items-center justify-between gap-4 border-t border-white/25 py-6 text-sm">
      <span class="flex items-center gap-2 font-semibold"><Mark size={20} />Ekin</span>
      <span>Content that keeps growing.</span>
    </footer>
  </section>
</main>

<style>
  .head {
    position: sticky;
    top: 0;
    z-index: 40;
    border-bottom: 1px solid transparent;
    transition:
      background-color 0.3s,
      border-color 0.3s;
  }
  .stuck {
    background: var(--color-ground);
    border-color: var(--color-line);
  }
  .rise {
    animation: rise 0.9s var(--settle) both;
    animation-delay: var(--d, 0ms);
  }
  @keyframes rise {
    from {
      opacity: 0;
      translate: 0 22px;
    }
  }
  .window {
    width: min(1200px, 100% - 32px);
    height: 660px;
    margin: 48px auto 0;
    overflow: hidden;
    text-align: left;
    background: #fff;
    border: 1px solid #dcdce5;
    border-radius: 22px;
    box-shadow: var(--shadow-window);
  }
  :global(.faq svg) {
    transition: rotate 0.45s var(--spring);
  }
  :global(.faq[data-state="open"] svg) {
    rotate: 45deg;
  }
  :global(.fold[data-state="open"]) {
    animation: unfold 0.42s var(--settle);
  }
  :global(.fold[data-state="closed"]) {
    animation: unfold 0.24s ease-in reverse;
  }
  @keyframes -global-unfold {
    from {
      height: 0;
      opacity: 0;
    }
    to {
      height: var(--bits-accordion-content-height);
    }
  }
</style>
