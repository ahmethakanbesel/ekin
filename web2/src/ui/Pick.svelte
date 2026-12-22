<script lang="ts" module>
  export interface Option { value: string; text: string; hint?: string; disabled?: boolean; group?: string }
</script>

<script lang="ts">
  import { Combobox, Select } from "bits-ui"
  import type { Snippet } from "svelte"
  import Check from "@lucide/svelte/icons/check"
  import ChevronDown from "@lucide/svelte/icons/chevron-down"

  /** Chooses one option from a list; with `find`, by typing part of it. */
  let {
    value,
    onpick,
    options,
    label,
    id,
    find = false,
    placeholder = "",
    empty = "",
    disabled = false,
    invalid = false,
    describedby,
    onblur,
    small = false,
    class: cls = "",
    item,
  }: {
    value: string
    onpick: (v: string) => void
    options: Option[]
    label?: string
    id?: string
    find?: boolean
    placeholder?: string
    empty?: string
    disabled?: boolean
    invalid?: boolean
    describedby?: string
    onblur?: () => void
    small?: boolean
    class?: string
    /** Draws an option its own way, in the list and once chosen. */
    item?: Snippet<[Option]>
  } = $props()
  let typed = $state("")
  let open = $state(false)
  const current = $derived(options.find((o) => o.value === value))
  const list = $derived.by(() => {
    const q = typed.trim().toLowerCase().replaceAll("_", " ")
    const hits = q ? options.filter((o) => `${o.text} ${o.hint ?? ""}`.toLowerCase().replaceAll("_", " ").includes(q)) : options
    return hits.slice(0, 120)
  })
</script>

{#snippet row(o: Option, selected: boolean)}
  <span class="min-w-0 flex-1"><span class="block truncate">{#if item}{@render item(o)}{:else}{o.text}{/if}</span>{#if o.hint}<span class="block text-xs whitespace-normal text-muted">{o.hint}</span>{/if}</span>
  <Check class={selected ? "text-blue-ink" : "invisible"} />
{/snippet}

{#if find}
  <Combobox.Root type="single" {value} onValueChange={(v) => { if (v) onpick(v) }} bind:open onOpenChange={(o) => { typed = ""; if (!o) onblur?.() }} {disabled} inputValue={open ? undefined : (current?.text ?? value)}>
    <div class={["relative", cls]}>
      <Combobox.Input {id} class="input pr-9" aria-label={label} aria-invalid={invalid || undefined} aria-describedby={describedby} {placeholder} oninput={(e) => { typed = e.currentTarget.value; open = true }} onfocus={(e) => e.currentTarget.select()} />
      <Combobox.Trigger class="absolute inset-y-0 right-0 grid w-9 place-items-center text-muted" aria-label={label ?? placeholder}><ChevronDown /></Combobox.Trigger>
    </div>
    <Combobox.Portal>
      <Combobox.Content class="float menu scroll z-[82]! max-h-72 w-(--bits-combobox-anchor-width) min-w-56" sideOffset={6}>
        {#each list as o (o.value)}
          <Combobox.Item value={o.value} label={o.text} disabled={o.disabled} class="menu-item">{#snippet children({ selected })}{@render row(o, selected)}{/snippet}</Combobox.Item>
        {:else}<p class="px-2.5 py-2 text-sm text-muted">{empty}</p>{/each}
      </Combobox.Content>
    </Combobox.Portal>
  </Combobox.Root>
{:else}
  <Select.Root type="single" {value} onValueChange={(v) => onpick(v)} onOpenChange={(o) => { if (!o) onblur?.() }} {disabled} items={options.map((o) => ({ value: o.value, label: o.text }))}>
    <Select.Trigger {id} class={["input flex items-center gap-2 text-left", small && "min-h-8 rounded-lg! py-1! text-sm", cls]} aria-label={label ? `${label}: ${current?.text ?? placeholder}` : undefined} aria-invalid={invalid || undefined} aria-describedby={describedby}>
      <span class={["min-w-0 flex-1 truncate", !current && "text-muted"]}>{#if current && item}{@render item(current)}{:else}{current?.text ?? (value || placeholder)}{/if}</span>
      <ChevronDown class="text-muted" />
    </Select.Trigger>
    <Select.Portal>
      <Select.Content class="float menu scroll z-[82]! max-h-[min(22rem,var(--bits-select-content-available-height))] w-max max-w-[min(26rem,92vw)] min-w-(--bits-select-anchor-width)" sideOffset={6}>
        {#each options as o, i (o.value)}
          {#if o.group && o.group !== options[i - 1]?.group}<p class="px-2.5 pt-2 pb-1 text-xs text-muted">{o.group}</p>{/if}
          <Select.Item value={o.value} label={o.text} disabled={o.disabled} class="menu-item data-disabled:opacity-45">{#snippet children({ selected })}{@render row(o, selected)}{/snippet}</Select.Item>
        {/each}
      </Select.Content>
    </Select.Portal>
  </Select.Root>
{/if}
