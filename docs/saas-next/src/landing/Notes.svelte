<script lang="ts">
  import { fade, fly } from "svelte/transition";
  import Check from "@lucide/svelte/icons/check";
  import ArrowUp from "@lucide/svelte/icons/arrow-up";
  import Cover from "../ui/Cover.svelte";
  import Segmented from "../ui/Segmented.svelte";
  import { ms } from "../motion";
  const steps = ["Reading your note", "Rewriting the script", "Rendering the video"];
  let phase = $state<"note" | "work" | "done">("note");
  let step = $state(0);
  let rev = $state("1");
  function send() {
    phase = "work";
    step = 0;
    const t = setInterval(() => {
      if (++step < steps.length) return;
      clearInterval(t);
      phase = "done";
      rev = "2";
    }, 950);
  }
</script>

<section id="notes" class="mx-3 rounded-[28px] bg-fill py-20 md:py-28">
  <div class="wrap">
    <div class="grid items-end gap-x-12 gap-y-4 lg:grid-cols-[1.25fr_1fr]">
      <h2 class="headline max-w-[15ch]">Tell it what is wrong. It tries again.</h2>
      <p class="lede">Pin a note to the second that bothers you. The same draft comes back as a new revision, and the old one stays there to compare.</p>
    </div>
    <div class="mt-12 grid gap-6 lg:grid-cols-[1.7fr_1fr]">
      <div class="relative overflow-hidden rounded-[20px] shadow-float">
        <div class="grid">
          {#key rev}
            <div class="col-start-1 row-start-1" in:fade={{ duration: 420 }} out:fade={{ duration: 420 }}>
              {#if rev === "1"}
                <div class="@container relative grid aspect-video content-center bg-[#d9d6d1] px-[7%] text-[#2a2724]"><p class="text-[clamp(18px,5cqw,38px)] leading-[1.08] font-semibold tracking-[-0.03em]">An introduction to the psychology of procrastination</p><p class="mt-[3%] text-[clamp(12px,2cqw,17px)]">In this video we will look at six topics.</p></div>
              {:else}<Cover art="later" title="Why your brain loves “later”" class="aspect-video w-full" />{/if}
            </div>
          {/key}
        </div>
        {#if phase === "work"}<div class="absolute inset-0 bg-[#161412]/45" transition:fade={{ duration: 260 }}></div>{/if}
        {#if rev === "1" && phase !== "work"}<span class="pin" in:fade={{ duration: 200 }} out:fade={{ duration: 120 }}>0:02</span>{/if}
      </div>
      <div class="panel grid min-h-[228px] rounded-[20px] p-6">
        {#if phase === "note"}
          <div class="col-start-1 row-start-1 flex flex-col" out:fade={{ duration: 100 }}>
            <p class="text-[13.5px] text-muted">Your note at 0:02, about the script</p>
            <p class="mt-2 mb-8 text-[22px] leading-snug tracking-[-0.01em]">Open on the confession. The intro takes too long.</p>
            <button class="btn btn-corn btn-lg mt-auto w-full" onclick={send}><ArrowUp />Send it back</button>
          </div>
        {:else if phase === "work"}
          <ul class="col-start-1 row-start-1 grid content-start gap-4" in:fade={{ duration: 200, delay: 100 }} aria-live="polite">
            {#each steps as s, i}<li class="flex items-center gap-3 transition-opacity duration-300 {i > step ? 'opacity-40' : ''}">{#if i < step}<span class="grid size-3.5 place-items-center text-green" in:fly={{ y: 4, duration: ms(260) }}><Check strokeWidth={3} /></span>{:else if i === step}<span class="spinner text-corn-ink"></span>{:else}<span class="size-3.5"></span>{/if}{s}</li>{/each}
          </ul>
        {:else}
          <div class="col-start-1 row-start-1" in:fly={{ y: 10, duration: ms(420), delay: ms(120) }}>
            <p class="text-[22px] leading-snug font-medium tracking-[-0.01em]">Revision 2 is ready for review.</p>
            <p class="mt-2 mb-6 text-muted">It opens on the confession and drops the list of topics.</p>
            <Segmented bind:value={rev} items={[{ id: "1", text: "Revision 1" }, { id: "2", text: "Revision 2" }]} name="Compare revisions" />
          </div>
        {/if}
      </div>
    </div>
  </div>
</section>

<style>
  .pin {
    position: absolute;
    left: 7%;
    bottom: 12%;
    padding: 5px 11px;
    border-radius: 99px 99px 99px 4px;
    background: #7eaee9;
    color: #0a1936;
    font-size: 14px;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
</style>
