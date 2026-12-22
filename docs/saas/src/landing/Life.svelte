<script lang="ts">
  // One piece, followed from idea to published. Scrolling moves it along; the steps are also buttons.
  import Art from "../ui/Art.svelte";
  import Check from "@lucide/svelte/icons/check";
  import { prefersReducedMotion } from "svelte/motion";

  const steps = [
    { name: "You plant an idea", text: "A sentence, a document from your knowledge base, or a search question your buyers ask." },
    { name: "Ekin drafts it", text: "It writes the script, records the voice and renders the video, on the schedule you set." },
    { name: "It waits for you", text: "Watch it, pin a note to the second that bothers you, or approve it. Nothing moves until you do." },
    { name: "One piece becomes several", text: "The video goes to YouTube. The article beside it goes to your repository, and Shorts are cut from the same recording." },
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
        <h2 id="how-title" class="display mb-5 md:mb-8">Follow one idea all the way out.</h2>
        <ol class="grid">
          {#each steps as s, i}
            <li>
              <button class={["step", { on: at === i }]} onclick={() => jump(i)} aria-current={at === i ? "step" : undefined}>
                <span class="text-lg font-semibold tracking-[-0.01em]">{s.name}</span>
                <span class="more"><span class="overflow-hidden"><span class="block max-w-[44ch] pt-1 text-muted">{s.text}</span></span></span>
              </button>
            </li>
          {/each}
        </ol>
      </div>
      <div class="stage" data-at={at} aria-hidden="true">
        <div class="note"><span class="block text-[13px] text-muted">New idea</span>Why do we put off the things we care about?</div>
        <div class="short s1"><Art art={0} t={0.35} class="h-full" /></div>
        <div class="short s2"><Art art={0} t={0.7} class="h-full" /></div>
        <div class="video">
          <Art art={0} t={at * 0.22} title="Why your brain loves “later”" class="h-full" />
          <div class="blank">
            <p class="flex items-center gap-2 text-blue"><span class="spinner"></span>Writing the script</p>
            {#each ["Let’s start with a confession: this video was supposed to be finished last Tuesday.", "When a task feels boring or threatening, your brain looks for relief now.", "We picture our future selves almost like strangers."] as l, i}<p class="typed" style:--i={i}>{l}</p>{/each}
          </div>
          <div class="pin"><span></span><p>Open on the confession line</p></div>
          <div class="ok"><Check strokeWidth={3} /></div>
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
    height: 330vh;
  }
  .stick {
    position: sticky;
    top: 0;
    height: 100vh;
    height: 100svh;
    display: grid;
    align-items: center;
    padding-top: 56px;
    overflow: clip;
  }
  .step {
    width: 100%;
    padding: 11px 0;
    text-align: left;
    color: var(--color-muted);
    transition: color 0.3s;
  }
  .step:hover,
  .step.on {
    color: var(--color-ink);
  }
  .more {
    display: grid;
    grid-template-rows: 0fr;
    opacity: 0;
    transition:
      grid-template-rows 0.55s var(--settle),
      opacity 0.3s;
  }
  .on .more {
    grid-template-rows: 1fr;
    opacity: 1;
  }
  .stage {
    position: relative;
    aspect-ratio: 1.12;
    border-radius: 28px;
    background: #e3e9fa;
    overflow: hidden;
    container-type: inline-size;
  }
  .stage > * {
    position: absolute;
    transition:
      translate 0.9s var(--settle),
      scale 0.9s var(--settle),
      rotate 0.9s var(--settle),
      opacity 0.4s;
  }
  .note {
    left: 18%;
    top: 34%;
    width: 64%;
    padding: 5cqw;
    border-radius: 18px;
    background: #fff;
    box-shadow: var(--shadow-float);
    font-size: max(15px, 4cqw);
    font-weight: 600;
    line-height: 1.25;
    letter-spacing: -0.02em;
  }
  .video {
    left: 10%;
    top: 25%;
    width: 80%;
    aspect-ratio: 16/9;
    border-radius: 18px;
    overflow: hidden;
    box-shadow: var(--shadow-float);
  }
  .blank {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 2.2cqw;
    padding: 5cqw;
    background: #fff;
    font-size: max(11px, 2.7cqw);
    line-height: 1.35;
    font-weight: 600;
    clip-path: inset(0 0 0 0);
    transition: clip-path 1.1s var(--settle);
  }
  .typed {
    font-weight: 450;
    clip-path: inset(0 100% 0 0);
  }
  .stage:not([data-at="0"]) .typed {
    clip-path: inset(0 0 0 0);
    transition: clip-path 1s linear calc(300ms + var(--i) * 700ms);
  }
  .pin,
  .ok {
    position: absolute;
    transition:
      scale 0.6s var(--spring),
      opacity 0.25s;
  }
  .pin {
    right: 5%;
    top: 9%;
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 13px;
    border-radius: 12px;
    background: #fff;
    font-size: 13px;
    font-weight: 600;
    transform-origin: 100% 0;
  }
  .pin span {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: #e08a00;
  }
  .ok {
    right: 5%;
    top: 9%;
    display: grid;
    place-items: center;
    width: 38px;
    height: 38px;
    border-radius: 50%;
    background: var(--color-green);
    color: #fff;
  }
  .short {
    top: 53%;
    width: 17%;
    aspect-ratio: 9/16;
    border-radius: 13px;
    overflow: hidden;
    box-shadow: var(--shadow-card);
  }
  .s1 {
    left: 8%;
  }
  .s2 {
    left: 28%;
  }
  .sheet {
    left: 50%;
    top: 53%;
    width: 42%;
    height: 60%;
    padding: 4cqw;
    border-radius: 14px;
    background: #fff;
    box-shadow: var(--shadow-card);
    font-size: max(10px, 2.2cqw);
    line-height: 1.5;
  }
  .sheet strong {
    display: block;
    margin-bottom: 0.6em;
    font-size: 1.45em;
    line-height: 1.12;
    letter-spacing: -0.02em;
  }

  /* Idea */
  [data-at="0"] .video {
    translate: 0 26%;
    scale: 0.7;
    opacity: 0;
  }
  /* Draft */
  .stage:not([data-at="0"]) .note {
    translate: 0 -62cqw;
    scale: 0.8;
  }
  .stage:not([data-at="0"], [data-at="1"]) .blank {
    clip-path: inset(0 0 0 100%);
  }
  /* Review */
  .stage:not([data-at="2"]) .pin,
  .stage:not([data-at="3"]) .ok {
    scale: 0.3;
    opacity: 0;
  }
  /* Out */
  [data-at="3"] .video {
    translate: 0 -34%;
    scale: 0.86;
  }
  .stage:not([data-at="3"]) .short,
  .stage:not([data-at="3"]) .sheet {
    scale: 0.6;
    opacity: 0;
    translate: 0 -34%;
  }
  [data-at="3"] .s2 {
    transition-delay: 60ms;
  }
  [data-at="3"] .sheet {
    transition-delay: 120ms;
  }
  @media (max-width: 767px) {
    .stage {
      aspect-ratio: 1.2;
    }
    .step {
      padding: 6px 0;
    }
  }
</style>
