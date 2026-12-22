<script lang="ts">
  import type { Template } from "@/api/client"
  import { m } from "@/i18n"
  import "./fonts.css"
  import { headingStyle, titleColours } from "./model"
  /** A template's title card: its name in its heading font, on its first colour. `mini` is a swatch for lists. */
  let { template: t, size = "md" }: { template: Pick<Template, "name" | "palette" | "headingFont">; size?: "mini" | "md" | "lg" } = $props()
  const c = $derived(titleColours(t.palette))
</script>

{#if size === "mini"}<span class="inline-flex h-5 w-8 shrink-0 items-center justify-center rounded-[0.3125rem] text-[0.6875rem] leading-none" style="background:{c.background};color:{c.text};{headingStyle(t.headingFont)}" aria-hidden="true">Aa</span>
{:else}
  <div class={["flex aspect-video flex-col justify-end overflow-hidden", size === "lg" ? "gap-3 p-[8%]" : "gap-2 p-5"]} style="background:{c.background};color:{c.text}" aria-hidden="true">
    {#if c.accent}<span class={["block rounded-full", size === "lg" ? "h-1.5 w-16" : "h-1 w-10"]} style="background:{c.accent}"></span>{/if}
    <span class={["line-clamp-2 leading-[1.1] tracking-tight break-words", size === "lg" ? "text-5xl" : "text-2xl"]} style={headingStyle(t.headingFont)}>{t.name || m.templates.form.namePlaceholder}</span>
  </div>
{/if}
