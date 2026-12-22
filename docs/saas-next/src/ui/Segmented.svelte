<script lang="ts">
  import { ToggleGroup } from "bits-ui";
  let { value = $bindable(), items, name, onpick }: { value: string; items: { id: string; text: string }[]; name: string; onpick?: (v: string) => void } = $props();
  let root = $state<HTMLElement | null>(null);
  let box = $state<{ x: number; w: number }>();
  function measure() {
    const on = root?.querySelector<HTMLElement>('[data-state="on"]');
    if (on) box = { x: on.offsetLeft, w: on.offsetWidth };
  }
  $effect(() => {
    void value;
    void items;
    if (!root) return;
    measure();
    const ro = new ResizeObserver(measure);
    ro.observe(root);
    return () => ro.disconnect();
  });
</script>

<ToggleGroup.Root type="single" bind:ref={root} aria-label={name} class="relative inline-flex max-w-full rounded-[11px] bg-fill p-[3px]" bind:value={() => value, (v) => { if (v) { value = v; onpick?.(v); } }}>
  {#if box}<span class="pill" style="translate:{box.x}px 0;width:{box.w}px"></span>{/if}
  {#each items as i (i.id)}
    <ToggleGroup.Item value={i.id} class="relative h-[30px] rounded-lg px-3 text-[13.5px] font-medium whitespace-nowrap text-muted transition-colors hover:text-ink data-[state=on]:text-ink">{i.text}</ToggleGroup.Item>
  {/each}
</ToggleGroup.Root>

<style>
  .pill {
    position: absolute;
    left: 0;
    top: 3px;
    height: 30px;
    border-radius: 8px;
    background: light-dark(#fff, #3a3733);
    box-shadow: var(--sh-control);
    transition:
      translate var(--move) var(--spring),
      width var(--move) var(--settle);
  }
</style>
