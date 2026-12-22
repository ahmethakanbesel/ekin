<script lang="ts">
  import type { Snippet } from "svelte"
  import Alert from "@lucide/svelte/icons/circle-alert"
  import Info from "@lucide/svelte/icons/info"
  import Check from "@lucide/svelte/icons/circle-check"
  type Tone = "danger" | "warning" | "work" | "ok" | "muted"
  let { title, tone = "danger", children, action }: { title: string; tone?: Tone; children?: Snippet; action?: Snippet } = $props()
  const look: Record<Tone, string> = { danger: "bg-red-soft [&>svg]:text-red", warning: "bg-blue-soft [&>svg]:text-blue-ink", work: "bg-work-soft [&>svg]:text-work", ok: "bg-green-soft [&>svg]:text-green", muted: "bg-fill [&>svg]:text-muted" }
</script>

<div class={["flex flex-wrap items-start gap-x-3 gap-y-2 rounded-xl px-4 py-3", look[tone]]} role={tone === "danger" ? "alert" : undefined}>
  <span class="contents [&>svg]:mt-[0.15rem]">{#if tone === "work"}<span class="spinner mt-1 text-work"></span>{:else if tone === "ok"}<Check />{:else if tone === "muted"}<Info />{:else}<Alert />{/if}</span>
  <div class="min-w-0 flex-1 basis-52"><p class="font-medium">{title}</p>{#if children}<div class="mt-0.5 text-sm">{@render children()}</div>{/if}</div>
  {#if action}<div class="flex flex-wrap gap-2">{@render action()}</div>{/if}
</div>
