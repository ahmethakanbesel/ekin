<script lang="ts">
  import { ToggleGroup } from "bits-ui"
  let { value, onpick, items, name, disabled = false }: { value: string; items: { id: string; text: string; count?: string | number | null }[]; name: string; onpick: (v: string) => void; disabled?: boolean } = $props()
  let root = $state<HTMLElement | null>(null)
  let box = $state<{ x: number; w: number }>()
  function measure() {
    const on = root?.querySelector<HTMLElement>('[data-state="on"]')
    if (on) box = { x: on.offsetLeft, w: on.offsetWidth }
  }
  $effect(() => {
    void value
    void items
    if (!root) return
    measure()
    const ro = new ResizeObserver(measure)
    ro.observe(root)
    return () => ro.disconnect()
  })
</script>

<div class="scroll max-w-full [scrollbar-width:none]">
  <ToggleGroup.Root type="single" bind:ref={root} aria-label={name} {disabled} class="relative inline-flex rounded-[0.6875rem] bg-fill p-[0.1875rem]" bind:value={() => value, (v) => { if (v) onpick(v) }}>
    {#if box}<span class="pill" style="translate:{box.x}px 0;width:{box.w}px"></span>{/if}
    {#each items as i (i.id)}
      <ToggleGroup.Item value={i.id} class="relative flex min-h-[1.875rem] items-center gap-1.5 rounded-lg px-3 text-[0.84375rem] font-medium whitespace-nowrap text-muted transition-colors hover:text-ink data-[state=on]:text-ink">{i.text}{#if i.count}<span class="num text-xs text-muted">{i.count}</span>{/if}</ToggleGroup.Item>
    {/each}
  </ToggleGroup.Root>
</div>

<style>
  .pill {
    position: absolute;
    left: 0;
    top: 0.1875rem;
    bottom: 0.1875rem;
    border-radius: 0.5rem;
    background: light-dark(#fff, #363942);
    box-shadow: var(--sh-control);
    transition:
      translate var(--move) var(--spring),
      width var(--move) var(--settle);
  }
</style>
