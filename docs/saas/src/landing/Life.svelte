<script lang="ts">
  // One piece, followed from idea to published. Scrolling moves it along; the steps are also buttons.
  import Art from "../ui/Art.svelte";
  import { prefersReducedMotion } from "svelte/motion";

  const steps = [
    { name: "You plant an idea", text: "A sentence, a document from your knowledge base, or a search question your buyers ask." },
    { name: "Ekin drafts it", text: "It writes the script, records the voice and renders the video, on the schedule you set." },
    { name: "It stops at the line", text: "Watch it, pin a note to the second that bothers you, or approve it. Nothing moves until you do." },
    { name: "It crosses, and branches", text: "The video goes to YouTube. The article beside it goes to your repository, and Shorts are cut from the same recording." },
  ];
  let section: HTMLElement;
  let at = $state(0);

  function place() {
    const box = section.getBoundingClientRect();
    const p = -box.top / (box.height - innerHeight);
    at = Math.max(0, Math.min(steps.length - 1, Math.floor(p * steps.length)));
  }
  function jump(i: number) {
    const box = section.getBoundingClientRect();
    scrollTo({ top: scrollY + box.top + ((i + 0.5) / steps.length) * (box.height - innerHeight), behavior: prefersReducedMotion.current ? "instant" : "smooth" });
  }
</script>

<svelte:window onscroll={place} onresize={place} />

<section bind:this={section} id="how" class="life" aria-labelledby="how-title">
  <div class="stick">
    <div class="wrap grid items-center gap-6 md:grid-cols-[1fr_1.25fr] md:gap-16">
      <div>
        <h2 id="how-title" class="display mb-5 md:mb-8">Follow one idea up.</h2>
        <ol class="grid">
          {#each steps as s, i}
            <li>
              <button class={["step", { on: at === i }]} onclick={() => jump(i)} aria-current={at === i ? "step" : undefined}>
                <span class="name">{s.name}</span>
                <span class="more"><span class="overflow-hidden"><span class="block max-w-[44ch] pt-1.5 pb-1 text-lg leading-snug">{s.text}</span></span></span>
              </button>
            </li>
          {/each}
        </ol>
      </div>
      <div class="stage" data-at={at} aria-hidden="true">
        <div class="stem"></div>
        <div class="note">Why do we put off the things we care about?</div>
        <div class="short s1"><Art art={0} t={0.35} class="h-full" /></div>
        <div class="short s2"><Art art={0} t={0.7} class="h-full" /></div>
        <div class="video">
          <Art art={0} t={at * 0.22} title="Why your brain loves “later”" class="h-full" />
          <div class="blank">
            <p class="flex items-center gap-2"><span class="growing"></span>Writing the script</p>
            {#each ["Let’s start with a confession: this video was supposed to be finished last Tuesday.", "When a task feels boring or threatening, your brain looks for relief now.", "We picture our future selves almost like strangers."] as l, i}<p class="typed" style:--i={i}>{l}</p>{/each}
          </div>
          <div class="pin"><span></span><p>Open on the confession line</p></div>
        </div>
        <div class="sheet">
          <strong>Why your brain loves “later”</strong>
          <p>This article was supposed to be finished last Tuesday. That is not laziness. When a task feels boring or threatening, the brain goes looking for relief, and later is the nearest place to find it.</p>
        </div>
      </div>
    </div>
  </div>
</section>

<style>
  .life {
    height: 340vh;
    background: var(--color-ground);
  }
  .stick {
    position: sticky;
    top: 0;
    height: 100vh;
    height: 100svh;
    display: grid;
    align-items: center;
    padding-top: 60px;
    overflow: clip;
  }
  .step {
    width: 100%;
    padding: 9px 16px 9px;
    text-align: left;
    border-radius: 0 24px 0 0;
    background: linear-gradient(var(--color-leaf), var(--color-leaf)) 0 100% / 100% 0% no-repeat;
    border-bottom: 2px solid var(--color-soil);
    transition: background-size 0.5s var(--grow);
  }
  .step:hover {
    background-size: 100% 8%;
  }
  .step.on {
    background-size: 100% 100%;
  }
  .name {
    font-family: var(--font-tall);
    font-weight: 800;
    font-size: clamp(24px, 2.5vw, 32px);
    line-height: 1;
  }
  .more {
    display: grid;
    grid-template-rows: 0fr;
    transition: grid-template-rows 0.55s var(--grow);
  }
  .on .more {
    grid-template-rows: 1fr;
  }
  /* The same line as everywhere: soil to 46%, sky above. */
  .stage {
    position: relative;
    height: min(78svh, 700px);
    border-radius: 0 110px 0 0;
    background: linear-gradient(var(--color-sky) 0 54%, var(--color-need) 54% calc(54% + 4px), var(--color-soil) calc(54% + 4px));
    overflow: hidden;
    container-type: inline-size;
  }
  .stage > * {
    position: absolute;
    transition:
      top 0.95s var(--grow),
      height 0.95s var(--grow),
      width 0.95s var(--grow),
      left 0.95s var(--grow),
      clip-path 0.8s var(--grow);
  }
  .stem {
    left: 28.5%;
    width: 4px;
    top: 100%;
    height: 60%;
    background: var(--color-leaf);
  }
  .note {
    left: 24%;
    top: 72%;
    width: 52%;
    padding: 3.5cqw;
    border-radius: 0 28px 0 0;
    background: var(--color-leaf);
    font-family: var(--font-tall);
    font-size: max(20px, 5.6cqw);
    font-weight: 800;
    line-height: 0.95;
  }
  .video {
    left: 14%;
    top: 58%;
    width: 72%;
    aspect-ratio: 16/9;
    border-radius: 0 44px 0 0;
    overflow: hidden;
    clip-path: inset(0);
  }
  .blank {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 2cqw;
    padding: 4cqw;
    background: var(--color-surface);
    font-size: max(12px, 2.7cqw);
    line-height: 1.3;
    font-weight: 700;
    clip-path: inset(0);
    transition: clip-path 0.8s var(--grow);
  }
  .typed {
    font-weight: 500;
    clip-path: inset(0 100% 0 0);
  }
  .stage:not([data-at="0"]) .typed {
    clip-path: inset(0);
    transition: clip-path 0.9s linear calc(300ms + var(--i) * 600ms);
  }
  .pin {
    position: absolute;
    left: 0;
    top: 0;
    padding: 10px 16px;
    background: var(--color-need);
    border-radius: 0 18px 0 0;
    font-weight: 700;
    transition: clip-path 0.5s var(--grow) 0.35s;
  }
  .short {
    top: 28%;
    width: 15%;
    height: 26%;
    border-radius: 0 22px 0 0;
    overflow: hidden;
  }
  .s1 {
    left: 8%;
  }
  .s2 {
    left: 25%;
  }
  .sheet {
    left: 56%;
    top: 14%;
    width: 36%;
    height: 40%;
    padding: 2.6cqw;
    border-radius: 0 36px 0 0;
    background: var(--color-surface);
    font-size: max(11px, 2cqw);
    line-height: 1.4;
    overflow: hidden;
  }
  .sheet strong {
    display: block;
    margin-bottom: 0.4em;
    font-family: var(--font-tall);
    font-weight: 800;
    font-size: 1.9em;
    line-height: 0.95;
  }

  [data-at="0"] .video {
    top: 100%;
    clip-path: inset(100% 0 0 0);
  }
  .stage:not([data-at="0"]) .note {
    clip-path: inset(100% 0 0 0);
  }
  .stage:not([data-at="0"], [data-at="1"]) .blank {
    clip-path: inset(0 0 100% 0);
  }
  .stage:not([data-at="2"]) .pin {
    clip-path: inset(100% 0 0 0);
  }
  [data-at="2"] .video {
    top: calc(54% + 4px);
  }
  [data-at="3"] .video {
    top: calc(54% - 23cqw);
    left: 8%;
    width: 41%;
  }
  [data-at="3"] .stem {
    top: 54%;
  }
  .stage:not([data-at="3"]) .short,
  .stage:not([data-at="3"]) .sheet {
    clip-path: inset(100% 0 0 0);
  }
  [data-at="3"] .short {
    top: 5%;
    height: 24%;
    transition-delay: 0.15s;
  }
  [data-at="3"] .sheet {
    transition-delay: 0.25s;
  }
  @media (max-width: 767px) {
    .stage {
      height: 42svh;
      border-radius: 0 64px 0 0;
    }
    .step {
      padding: 6px 12px;
    }
  }
</style>
