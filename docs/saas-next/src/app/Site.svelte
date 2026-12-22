<script lang="ts">
  import { Checkbox } from "bits-ui";
  import { fly, fade } from "svelte/transition";
  import Check from "@lucide/svelte/icons/check";
  import Chart from "../ui/Chart.svelte";
  import Count from "../ui/Count.svelte";
  import { findings, draft, toast } from "../store.svelte";
  import { ms } from "../motion";
  const picked = $derived(findings.filter((f) => f.picked));
  function fix() {
    const n = picked.length;
    draft(n === 1 ? `Fix: ${picked[0]!.text.toLowerCase()}` : `Fix ${n} findings on your site`, "Site fix", "Site audit");
    for (const f of picked) Object.assign(f, { claimed: true, picked: false });
    toast("Ekin is drafting the fix. It will wait for your review");
  }
</script>

<div class="relative h-full">
  <div class="scroll h-full px-4 py-5 pb-24 @4xl/shell:px-7">
    <h1 class="text-2xl">Site</h1>
    <p class="mt-1 mb-6 text-muted">northwind.example, 214 pages read on Monday at 04:00.</p>
    <div class="grid gap-x-10 gap-y-8 @5xl/shell:grid-cols-[1.1fr_1fr]">
      <section>
        <h2 class="mb-2 text-base">Open findings</h2>
        <ul class="border-t border-line">
          {#each findings as f (f.id)}
            <li class="border-b border-line">
              <label class="flex items-center gap-3 py-3 {f.claimed ? '' : 'cursor-pointer'}">
                {#if f.claimed}<span class="spinner mx-[3px] text-corn-ink"></span>
                {:else}
                  <Checkbox.Root bind:checked={f.picked} class="box" aria-label={f.text}>{#snippet children({ checked })}{#if checked}<span in:fade={{ duration: 80 }}><Check class="size-3.5" strokeWidth={3} /></span>{/if}{/snippet}</Checkbox.Root>
                {/if}
                <span class="min-w-0 flex-1"><span class="block leading-snug">{f.text}</span><span class="font-mono text-[12px] text-muted">{f.where}</span></span>
                <span class="text-[13px] {f.claimed ? 'text-corn-ink' : f.level === 'High' ? 'font-medium text-red' : 'text-muted'}">{f.claimed ? "Fix in draft" : f.level}</span>
              </label>
            </li>
          {/each}
        </ul>
      </section>
      <section>
        <h2 class="text-base">What the last fix did</h2>
        <p class="mt-0.5 mb-4 text-[13.5px] text-muted">Daily search clicks for /blog/why-later, sample data.</p>
        <Chart height={230} />
      </section>
    </div>
  </div>
  {#if picked.length}
    <div class="float absolute bottom-4 left-1/2 flex -translate-x-1/2 items-center gap-4 rounded-full p-1.5 pl-5 whitespace-nowrap" in:fly={{ y: 30, duration: ms(420) }} out:fade={{ duration: 120 }}>
      <span class="text-sm"><Count value={picked.length} /> selected</span><button class="btn btn-corn rounded-full" onclick={fix}>Draft a fix</button>
    </div>
  {/if}
</div>

<style>
  :global(.box) {
    display: grid;
    place-items: center;
    width: 20px;
    height: 20px;
    flex-shrink: 0;
    border-radius: 6px;
    border: 1.5px solid light-dark(#8f8a84, #6d6862);
    transition:
      background-color 0.15s,
      border-color 0.15s,
      scale var(--move) var(--spring);
  }
  :global(.box:active) {
    scale: 0.86;
  }
  :global(.box[data-state="checked"]) {
    background: var(--c-corn);
    border-color: var(--c-corn);
    color: #0a1936;
  }
</style>
