<script lang="ts">
  import { slide } from "svelte/transition";
  import { quintOut } from "svelte/easing";
  import ChevronDown from "@lucide/svelte/icons/chevron-down";
  import { models, prompts } from "../data.svelte";
  import { ms } from "../store.svelte";
  let { act, action = "Draft an answer" }: { act: (prompt: string) => void; action?: string } = $props();
  let open = $state(4);
  const heard = (cited: number[]) => cited.filter(Boolean).length;
</script>

<div class="text-left">
  <div class="cols px-5 py-3 text-[13px] text-muted max-sm:!hidden"><span>Question</span>{#each models as m}<span class="text-center">{m}</span>{/each}<span></span></div>
  {#each prompts as p, i}
    <div class="border-t border-line max-sm:first:border-t-0">
      <button class="cols group w-full px-5 py-3.5 text-left transition-colors hover:bg-ground" aria-expanded={open === i} onclick={() => (open = open === i ? -1 : i)}>
        <span class="font-semibold">{p.text}<span class="block text-[13px] font-normal text-muted sm:hidden">Named by {heard(p.cited)} of {models.length}</span></span>
        {#each p.cited as c, m}
          <span class="grid place-items-center max-sm:!hidden">
            <span class={["cell", c === 1 && "first", c > 1 && "named"]} style:--d="{(i + m) * 35}ms">{c ? (c === 1 ? "1st" : c === 2 ? "2nd" : "3rd") : "No"}</span>
          </span>
        {/each}
        <ChevronDown class={["text-muted transition-[rotate] duration-300", open === i && "rotate-180"].filter(Boolean).join(" ")} />
      </button>
      {#if open === i}
        <div transition:slide={{ duration: ms(340), easing: quintOut }}>
          <div class="flex flex-wrap items-center justify-between gap-4 px-5 pb-5">
            <p class="max-w-[52ch] text-muted">
              {#if heard(p.cited) === 0}No model names you here, so there is nothing of yours for them to cite yet.
              {:else}{models.filter((_, m) => p.cited[m]).join(", ")} {heard(p.cited) === 1 ? "names" : "name"} you. {heard(p.cited) < 4 ? "The others answer without you." : ""}{/if}
            </p>
            <button class="btn btn-plain" onclick={() => act(p.text)}>{action}</button>
          </div>
        </div>
      {/if}
    </div>
  {/each}
</div>

<style>
  .cols {
    display: grid;
    grid-template-columns: 1fr repeat(4, 92px) 18px;
    align-items: center;
    gap: 6px;
  }
  @media (max-width: 639px) {
    .cols {
      grid-template-columns: 1fr 18px;
    }
  }
  .cell {
    width: 100%;
    padding-block: 5px;
    border-radius: 8px;
    background: var(--color-sunk);
    color: var(--color-muted);
    text-align: center;
    font-size: 13px;
    font-weight: 500;
  }
  .named {
    background: #cfdbfd;
    color: #1c3a9c;
    font-weight: 600;
  }
  .first {
    background: var(--color-blue);
    color: #fff;
    font-weight: 600;
  }
</style>
