<script lang="ts">
  import { Accordion } from "bits-ui";
  import Plus from "@lucide/svelte/icons/plus";
  import Mark from "../ui/Mark.svelte";
  import Field from "../ui/Field.svelte";
  import SiteField from "../ui/SiteField.svelte";
  import Shell from "../app/Shell.svelte";
  import Shorts from "./Shorts.svelte";
  import Notes from "./Notes.svelte";
  import Asked from "./Asked.svelte";
  import Fix from "./Fix.svelte";
  import { ui } from "../store.svelte";
  import { go } from "../router.svelte";
  let view = $state("review");
  let y = $state(0);
  const links = [["shorts", "Shorts"], ["notes", "Review"], ["answers", "AI answers"], ["site", "Site fixes"], ["questions", "Questions"]];
  const jump = (id: string) => document.getElementById(id)?.scrollIntoView();
  const questions = [
    ["Can anything go out without me?", "No. Every video, article and site fix waits in review until someone on your team approves it. If nobody does, it stays there."],
    ["Where does it publish?", "Videos go to your YouTube channel. Articles and site fixes go to your website’s own repository, as a commit or a pull request."],
    ["Do I have to move my website?", "No. Ekin reads your live site and proposes edits to the code you already have. It never hosts your site."],
    ["Where do the ideas come from?", "From a brief you write, documents you upload, search opportunities, or open findings on your site. You choose one for each pipeline."],
    ["Which languages does it write in?", "English and Turkish. Each pipeline has its own language, and an article can be translated into the other one."],
  ];
</script>

<svelte:window bind:scrollY={y} />

<header class="fixed inset-x-0 top-0 z-50 px-3 pt-3">
  <div class={["nav mx-auto flex items-center gap-1 rounded-[18px] py-1.5 pr-1.5 pl-3", { lifted: y > 24 }]}>
    <a href="#/" class="mr-auto flex items-center gap-2.5 rounded-lg text-[17px] font-semibold tracking-[-0.025em]" onclick={() => scrollTo({ top: 0 })}><Mark size={28} />Ekin</a>
    <nav class="hidden lg:flex" aria-label="Page">{#each links as [id, text]}<button class="btn px-3 font-medium opacity-80 hover:opacity-100" onclick={() => jump(id!)}>{text}</button>{/each}</nav>
    <button class="btn btn-ink ml-2 rounded-[13px]" onclick={() => go("app/review")}>Open the demo</button>
  </div>
</header>

<main>
  <section class="hero relative overflow-hidden bg-sky pt-32 text-sky-ink md:pt-40">
    <Field gusts={ui.approvals} behind=".window" class="absolute inset-x-0 bottom-0 h-[785px] w-full md:h-[912px]" />
    <div class="wrap relative grid items-end gap-x-12 gap-y-7 lg:grid-cols-[1.25fr_1fr]">
      <h1 class="display outline-none" tabindex="-1" data-page-heading>Content that keeps growing.</h1>
      <div class="min-w-0">
        <p class="mb-6 max-w-[44ch] text-[18px] leading-[1.5] text-sky-muted">Ekin drafts videos, articles and site fixes on a schedule. You approve each one before it goes out.</p>
        <SiteField id="site-top" travels />
      </div>
    </div>
    <div class="wrap relative mt-16 pb-24 max-sm:w-[calc(100%-20px)] md:mt-28 md:pb-36">
      <div class="window h-[680px] overflow-hidden rounded-[20px] shadow-window max-md:h-[620px]"><Shell {view} onview={(v) => (view = v)} /></div>
    </div>
  </section>
  <p class="mt-5 px-5 text-center text-[14px] text-muted">That window is the app with a sample workspace. Approve something and watch the field.</p>

  <Shorts />
  <Notes />
  <Asked />
  <Fix />

  <section id="questions" class="wrap grid gap-x-12 gap-y-8 py-24 md:py-32 lg:grid-cols-[1fr_1.6fr]">
    <h2 class="headline">Before you ask</h2>
    <Accordion.Root type="single" class="border-t border-line">
      {#each questions as [q, a], i}
        <Accordion.Item value={String(i)} class="border-b border-line">
          <Accordion.Header level={3}><Accordion.Trigger class="faq flex w-full items-center justify-between gap-6 py-5 text-left text-[17px] font-medium">{q}<Plus class="text-muted" /></Accordion.Trigger></Accordion.Header>
          <Accordion.Content forceMount>{#snippet child({ props, open })}<div {...props} hidden={undefined} class={["fold", { open }]} inert={!open}><div class="min-h-0 overflow-hidden"><p class="max-w-[60ch] pb-6 text-base text-muted">{a}</p></div></div>{/snippet}</Accordion.Content>
        </Accordion.Item>
      {/each}
    </Accordion.Root>
  </section>

  <section class="relative mx-3 overflow-hidden rounded-[28px] bg-sky text-sky-ink">
    <Field gusts={ui.approvals} class="absolute inset-x-0 bottom-0 h-[210px] w-full" />
    <div class="relative grid grid-cols-[minmax(0,1fr)] justify-items-center gap-7 px-5 pt-24 pb-64 text-center">
      <h2 class="headline max-w-[16ch]">See what Ekin would draft for your site.</h2>
      <SiteField id="site-end" />
    </div>
  </section>
</main>
<footer class="wrap flex flex-wrap items-center justify-between gap-4 py-10 text-[14px] text-muted"><span class="flex items-center gap-2.5"><Mark size={22} />Ekin</span><span>A design mock. Northwind and its numbers are made up.</span></footer>

<style>
  .nav {
    max-width: 1184px;
    color: var(--c-sky-ink);
    transition:
      max-width var(--move) var(--settle),
      background-color 0.25s,
      box-shadow 0.25s;
  }
  .lifted {
    max-width: 880px;
    color: var(--c-ink);
    background: color-mix(in oklab, var(--c-raised) 88%, transparent);
    backdrop-filter: blur(18px) saturate(1.5);
    box-shadow: var(--sh-float);
  }
  .window {
    border: 1px solid light-dark(rgb(10 25 54 / 0.12), rgb(255 255 255 / 0.12));
  }
  :global(.faq svg) {
    transition: rotate var(--move) var(--spring);
  }
  :global(.faq[data-state="open"] svg) {
    rotate: 135deg;
  }
  .fold {
    display: grid;
    grid-template-rows: 0fr;
    opacity: 0;
    transition:
      grid-template-rows var(--move) var(--settle),
      opacity 0.2s;
  }
  .fold.open {
    grid-template-rows: 1fr;
    opacity: 1;
  }
</style>
