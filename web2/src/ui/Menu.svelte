<script lang="ts" module>
  import type { Component } from "svelte"
  export interface MenuEntry {
    text: string
    icon?: Component<{ class?: string }>
    run?: () => unknown
    href?: string
    download?: boolean
    external?: boolean
    danger?: boolean
    disabled?: boolean
    /** Draws a line above. */
    apart?: boolean
    hint?: string
    on?: boolean
  }
</script>

<script lang="ts">
  import { DropdownMenu } from "bits-ui"
  import type { Snippet } from "svelte"
  import Dots from "@lucide/svelte/icons/ellipsis"
  import Check from "@lucide/svelte/icons/check"

  let {
    items,
    label,
    trigger,
    class: cls = "btn btn-bare btn-icon btn-sm text-muted",
    align = "end",
    side = "bottom",
    head,
    disabled = false,
  }: {
    items: (MenuEntry | false | null | undefined)[]
    label: string
    trigger?: Snippet
    class?: string
    align?: "start" | "end" | "center"
    side?: "top" | "bottom" | "right" | "left"
    head?: Snippet
    disabled?: boolean
  } = $props()
  const shown = $derived(items.filter((i): i is MenuEntry => !!i))
  const ticks = $derived(shown.some((i) => i.on !== undefined))
</script>

<DropdownMenu.Root>
  <DropdownMenu.Trigger class={cls} aria-label={label} title={trigger ? undefined : label} {disabled}>
    {#if trigger}{@render trigger()}{:else}<Dots />{/if}
  </DropdownMenu.Trigger>
  <DropdownMenu.Portal>
    <DropdownMenu.Content class="float menu scroll z-[78]! max-h-[min(30rem,var(--bits-dropdown-menu-content-available-height))]" {align} {side} sideOffset={6}>
      {#if head}<div class="px-2.5 pt-1.5 pb-2">{@render head()}</div><div class="mb-1 h-px bg-line"></div>{/if}
      {#each shown as i, n (n)}
        {#if i.apart}<DropdownMenu.Separator class="my-1 h-px bg-line" />{/if}
        <DropdownMenu.Item class={["menu-item data-disabled:opacity-45", i.danger && "text-red"]} disabled={i.disabled} onSelect={() => i.run?.()}>
          {#snippet child({ props })}
            {#if i.href}
              <a {...props} href={i.href} download={i.download || undefined} target={i.external ? "_blank" : undefined} rel={i.external ? "noreferrer" : undefined}>{@render inside(i)}</a>
            {:else}<div {...props}>{@render inside(i)}</div>{/if}
          {/snippet}
        </DropdownMenu.Item>
      {/each}
    </DropdownMenu.Content>
  </DropdownMenu.Portal>
</DropdownMenu.Root>

{#snippet inside(i: MenuEntry)}
  {#if i.icon}<i.icon class={i.danger ? "" : "text-muted"} />{:else if ticks}<Check class={i.on ? "" : "invisible"} />{/if}
  <span class="min-w-0 flex-1"><span class="block">{i.text}</span>{#if i.hint}<span class="block max-w-64 text-xs text-muted">{i.hint}</span>{/if}</span>
{/snippet}
