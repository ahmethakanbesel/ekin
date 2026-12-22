<script lang="ts" module>
  export interface Figure { label: string; value: string; hint?: string; /** Change against the period before, as a fraction. */ delta?: number; /** Less is better. */ down?: boolean }
</script>

<script lang="ts">
  /** A few numbers side by side. */
  let { items, against }: { items: Figure[]; against?: string } = $props()
</script>

<dl class="panel grid grid-cols-[repeat(auto-fit,minmax(10rem,1fr))] overflow-hidden">
  {#each items as i (i.label)}
    <div class="-mr-px -mb-px min-w-0 border-r border-b border-line px-5 py-4">
      <dt class="truncate text-sm text-muted" title={i.label}>{i.label}</dt>
      <dd class="mt-0.5 flex flex-wrap items-baseline gap-x-2"><span class="num text-[1.625rem] leading-tight font-semibold">{i.value}</span>{#if i.delta !== undefined}<span class={["num text-sm font-medium", i.delta === 0 ? "text-muted" : i.delta > 0 !== !!i.down ? "text-green" : "text-red"]} title={against}>{i.delta > 0 ? "+" : ""}{Math.round(i.delta * 100)}%</span>{/if}</dd>
      {#if i.hint}<dd class="mt-0.5 text-[0.8125rem] text-muted">{i.hint}</dd>{/if}
    </div>
  {/each}
</dl>
