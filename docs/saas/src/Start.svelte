<script lang="ts">
  import { onMount } from "svelte";
  import { RadioGroup } from "bits-ui";
  import Mark from "./ui/Mark.svelte";
  import { go } from "./router.svelte";
  import { site } from "./store.svelte";

  const steps = ["Finding your pages", "Reading what they cover", "Checking for problems"];
  let done = $state(0);
  let first = $state("video");
  const ready = $derived(done >= steps.length);
  const choices = [
    { id: "video", name: "A weekly video", text: "With the article beside it" },
    { id: "article", name: "Articles", text: "Written from questions people search" },
    { id: "fixes", name: "Site fixes", text: "Pull requests, a few at a time" },
  ];
  onMount(() => {
    const timer = setInterval(() => {
      done++;
      if (done >= steps.length) clearInterval(timer);
    }, 1100);
    return () => clearInterval(timer);
  });
</script>

<div class="scene">
  <div class="soil on-soil" style:--done={done / steps.length}>
    <a href="#/" class="flex w-fit items-center gap-1.5 font-tall text-4xl leading-none font-extrabold"><Mark size={36} />Ekin</a>
    <ol class="stalk" aria-live="polite">
      {#each steps as s, i}
        <li class={{ yes: i < done, now: i === done }}><span>{s}</span></li>
      {/each}
    </ol>
  </div>
  <main class="px-5 py-10 md:px-[7vw] md:py-[12vh]">
    <p class="mb-2 text-xl font-bold break-all">{site.host}</p>
    <h1 class="max-w-[11ch] text-[clamp(3.2rem,7vw,6rem)]">{ready ? "What should grow first?" : "Turning over the soil"}</h1>
    {#if ready}
      <div class="choices">
        <RadioGroup.Root bind:value={first} class="mt-8 grid max-w-[520px] gap-2" aria-label="First pipeline">
          {#each choices as c}
            <RadioGroup.Item value={c.id} class="pick"><span class="block font-tall text-[28px] leading-none font-extrabold">{c.name}</span><span class="mt-1 block">{c.text}</span></RadioGroup.Item>
          {/each}
        </RadioGroup.Root>
        <button class="btn btn-soil mt-6 !h-14 !px-7 !text-xl" onclick={() => go("app/today")}>Open my workspace</button>
      </div>
    {:else}
      <p class="mt-5 text-xl">This takes a moment.</p>
    {/if}
    <p class="mt-8 max-w-[44ch] text-[15px] text-muted">Preview: the steps are simulated and your site is not contacted.</p>
  </main>
</div>

<style>
  .scene {
    display: grid;
    min-height: 100dvh;
    background: var(--color-sky);
  }
  .soil {
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    gap: 28px;
    padding: 20px;
    background: var(--color-soil);
    color: #fff;
  }
  /* The stalk is built from the ground up, one segment per step. */
  .stalk {
    display: flex;
    flex-direction: column-reverse;
    gap: 5px;
  }
  .stalk li {
    position: relative;
    display: flex;
    align-items: flex-end;
    height: 52px;
    padding: 8px 14px;
    font-weight: 700;
    font-size: 18px;
    color: var(--color-leaf);
    overflow: hidden;
    transition: color 0.3s;
  }
  .stalk li:last-child {
    border-radius: 0 32px 0 0;
  }
  .stalk li::before {
    content: "";
    position: absolute;
    inset: 0;
    background: var(--color-leaf);
    clip-path: inset(100% 0 0 0);
    transition: clip-path 0.7s var(--grow);
  }
  .stalk .now {
    background-image: linear-gradient(var(--color-soil), var(--color-soil)), var(--hatch);
    background-size:
      100% 36px,
      auto;
    background-position: 0 100%;
    background-repeat: no-repeat, repeat;
  }
  .stalk .yes {
    color: var(--color-ink);
  }
  .stalk .yes::before {
    clip-path: inset(0);
  }
  .stalk span {
    position: relative;
  }
  .choices {
    animation: grow 0.7s var(--grow);
  }
  :global(.pick) {
    padding: 14px 18px;
    text-align: left;
    border-radius: 0 24px 0 0;
    background: linear-gradient(var(--color-leaf), var(--color-leaf)) 0 100% / 100% 0% no-repeat var(--color-ground);
    transition: background-size 0.4s var(--grow);
  }
  :global(.pick:hover) {
    background-size: 100% 10%;
  }
  :global(.pick[data-state="checked"]) {
    background-size: 100% 100%;
  }
  @media (min-width: 768px) {
    .scene {
      grid-template-columns: 320px 1fr;
    }
    .soil {
      padding: 28px;
    }
    .stalk li {
      height: 17vh;
    }
  }
</style>
