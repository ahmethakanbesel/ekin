<script>
  import { Check, Plus, ArrowUpRight } from "@lucide/svelte";
  let { draft } = $props();
  const engines = ["ChatGPT", "Gemini", "Perplexity"];
  const prompts = [
    ["How can I automate a technical blog?", [true, true, true]],
    ["What tools track brand mentions in AI answers?", [false, true, false]],
    ["How do I turn articles into YouTube shorts?", [true, false, true]],
    ["How can a small team review AI content?", [false, false, false]],
    ["What is a content pipeline?", [true, true, false]],
    ["Can I self-host an AI writing assistant?", [true, false, false]],
  ];
  const counts = engines.map(
    (_, i) => prompts.filter(([, matches]) => matches[i]).length,
  );
  let engine = $state(0);
  let gaps = $state(false);
</script>

<p class="mb-6">
  Select an answer engine to see which prompts cited your site in the latest
  check.
</p>
<div class="grid sm:grid-cols-3 gap-4 mb-7">
  {#each engines as name, i}
    <button
      class="panel p-5 text-left"
      aria-pressed={engine === i}
      onclick={() => (engine = i)}
    >
      <div class="flex items-center justify-between">
        {name}<ArrowUpRight />
      </div>
      <div class="flex items-baseline gap-3 mt-3">
        <strong class="text-3xl font-semibold tracking-tight">
          {Math.round((counts[i] / prompts.length) * 100)}%
        </strong>
        <p>{counts[i]} of {prompts.length} prompts</p>
      </div>
      <div class="flex gap-1 mt-4">
        {#each prompts as [, matches]}<span
            class="rounded-full h-1.5 flex-1"
            style:background={matches[i]
              ? ["#18aa87", "#4285ff", "#955fec"][i]
              : "#e9ebf0"}
          ></span>{/each}
      </div>
    </button>
  {/each}
</div>
<section class="panel">
  <div class="flex flex-wrap justify-between gap-3 items-center p-5">
    <h2>{engines[engine]} responses</h2>
    <label class="flex gap-2 items-center">
      <input type="checkbox" bind:checked={gaps} />Missing citations only
    </label>
  </div>
  {#each prompts as [prompt, matches]}
    {#if !gaps || !matches[engine]}
      <div
        class="flex gap-3 items-center flex-wrap p-5 border-t border-zinc-100"
      >
        <span class="mr-auto max-sm:w-full">{prompt}</span>
        {#if matches[engine]}<span class="text-emerald-700 flex gap-1">
            <Check />Cited
          </span>
        {:else}<span class="text-zinc-500">No citation</span><button
            class="btn"
            onclick={() => draft(prompt)}
          >
            <Plus />Draft story
          </button>{/if}
      </div>
    {/if}
  {/each}
</section>

<style>
  button[aria-pressed="true"] {
    border-color: #5888ed;
    box-shadow: 0 0 0 3px #deeaff;
  }
</style>
