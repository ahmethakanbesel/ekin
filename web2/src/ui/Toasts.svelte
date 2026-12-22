<script lang="ts">
  import { fly, fade } from "svelte/transition"
  import { flip } from "svelte/animate"
  import X from "@lucide/svelte/icons/x"
  import Alert from "@lucide/svelte/icons/circle-alert"
  import { ms } from "@/lib/motion"
  import { m } from "@/i18n"
  import { toasts, toast } from "@/lib/toast.svelte"
</script>

<div class="pointer-events-none fixed inset-x-0 bottom-22 z-[90] grid justify-items-center gap-2 px-4 lg:bottom-6" role="status">
  {#each toasts as t (t.id)}
    <div class="pointer-events-auto flex min-h-11 max-w-[min(38rem,100%)] items-center gap-3 rounded-[1.375rem] border border-white/12 bg-[#191b21] py-2 pr-2.5 pl-4.5 text-sm text-white shadow-float" in:fly={{ y: 28, duration: ms(380) }} out:fade={{ duration: 140 }} animate:flip={{ duration: ms(320) }}>
      {#if t.tone === "bad"}<Alert class="text-[#ff93a6]" />{/if}
      <div class="min-w-0 pr-1"><p>{t.text}</p>{#if t.description}<p class="text-white/70">{t.description}</p>{/if}</div>
      {#if t.action}<button class="min-h-8 rounded-full bg-white/15 px-3 font-medium whitespace-nowrap transition-colors hover:bg-white/25 focus-visible:outline-white" onclick={() => { t.action?.onClick(); toast.dismiss(t.id) }}>{t.action.label}</button>{/if}
      <button class="grid size-7 shrink-0 place-items-center rounded-full text-white/70 hover:bg-white/15 hover:text-white focus-visible:outline-white" aria-label={m.common.close} onclick={() => toast.dismiss(t.id)}><X /></button>
    </div>
  {/each}
</div>
