<script lang="ts">
  import { onMount } from "svelte";
  import { slide } from "svelte/transition";
  import { quintOut } from "svelte/easing";
  import { RadioGroup } from "bits-ui";
  import Globe from "@lucide/svelte/icons/globe";
  import Mark from "./ui/Mark.svelte";
  import { go } from "./router.svelte";
  import { ms, site } from "./store.svelte";

  const steps = ["Finding your pages", "Reading what they cover", "Checking for problems"];
  let done = $state(0);
  let first = $state("video");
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

<div class="grid min-h-dvh grid-rows-[64px_1fr]">
  <header class="wrap flex items-center"><a href="#/" class="flex items-center gap-2 text-xl font-bold tracking-[-0.02em]"><Mark size={28} />Ekin</a></header>
  <main class="mx-auto w-[min(480px,calc(100%-40px))] pt-[8vh] pb-16">
    <h1 class="text-[34px] leading-[1.08] tracking-[-0.03em]">{done < steps.length ? "Getting to know your site" : "What should Ekin make first?"}</h1>
    <p class="mt-2 mb-7 text-muted">{done < steps.length ? "This takes a moment." : "You can change this or add more later."}</p>

    <div class="card overflow-hidden">
      <div class="flex items-center gap-3 px-5 py-4 text-base font-semibold" style:view-transition-name="site"><Globe class="text-muted" /><span class="truncate">{site.host}</span></div>
      <ul class="border-t border-line px-5 py-2" aria-live="polite">
        {#each steps as s, i}
          <li class={["flex items-center gap-3 py-2 transition-opacity duration-300", i > done && "opacity-55"]}>
            <span class={["dot", { yes: i < done }]}>
              {#if i < done}<svg class="draw" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path pathLength="1" d="M5 12.5l4.5 4.5L19 7.5" /></svg>
              {:else if i === done}<span class="spinner text-blue"></span>{/if}
            </span>{s}
          </li>
        {/each}
      </ul>
    </div>

    {#if done >= steps.length}
      <div in:slide={{ duration: ms(520), easing: quintOut }}>
        <RadioGroup.Root bind:value={first} class="grid gap-2 pt-5" aria-label="First pipeline">
          {#each choices as c}
            <RadioGroup.Item value={c.id} class="pick flex items-center gap-3.5 rounded-2xl border border-line bg-surface px-5 py-3.5 text-left">
              <span class="ring"></span><span><span class="block font-semibold">{c.name}</span><span class="text-sm text-muted">{c.text}</span></span>
            </RadioGroup.Item>
          {/each}
        </RadioGroup.Root>
        <button class="btn btn-primary mt-5 !h-12 w-full !text-base" onclick={() => go("app/today")}>Open my workspace</button>
      </div>
    {/if}
    <p class="mt-5 text-center text-[13px] text-muted">Preview: the steps are simulated and your site is not contacted.</p>
  </main>
</div>

<style>
  .dot {
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    border-radius: 50%;
    transition:
      background-color 0.25s,
      scale 0.5s var(--spring);
    scale: 0.85;
  }
  .dot.yes {
    scale: 1;
    background: var(--color-green);
    color: #fff;
  }
  :global(.pick) {
    transition:
      border-color 0.2s,
      background-color 0.2s,
      scale 0.45s var(--spring);
  }
  :global(.pick:active) {
    scale: 0.985;
  }
  :global(.pick[data-state="checked"]) {
    border-color: var(--color-blue);
    background: var(--color-blue-soft);
  }
  .ring {
    width: 20px;
    height: 20px;
    flex-shrink: 0;
    border-radius: 50%;
    border: 1.5px solid #a9a9b8;
    background: #fff;
    transition: border 0.4s var(--spring);
  }
  :global(.pick[data-state="checked"]) .ring {
    border: 6px solid var(--color-blue);
  }
</style>
