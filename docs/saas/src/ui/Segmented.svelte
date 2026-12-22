<script lang="ts" generics="T extends string">
  import { RadioGroup } from "bits-ui";
  import Count from "./Count.svelte";

  let {
    value = $bindable(),
    options,
    label,
  }: { value: T; options: { id: T; label: string; count?: number }[]; label: string } = $props();

  let pill = $state({ x: 0, w: 0 });
  let ready = $state(false);
  function track(node: HTMLElement) {
    const measure = () => {
      const on = node.querySelector<HTMLElement>("[data-state=checked]");
      if (on) pill = { x: on.offsetLeft, w: on.offsetWidth };
    };
    const watch = new ResizeObserver(measure);
    watch.observe(node);
    for (const item of node.querySelectorAll("[role=radio]")) watch.observe(item);
    const states = new MutationObserver(measure);
    states.observe(node, { subtree: true, attributeFilter: ["data-state"] });
    measure();
    requestAnimationFrame(() => (ready = true));
    return () => {
      watch.disconnect();
      states.disconnect();
    };
  }
</script>

<div class="relative w-fit max-w-full rounded-xl bg-[#e9e9ef] p-[3px]" {@attach track}>
  <span class={["pill", { ready }]} style:width="{pill.w}px" style:translate="{pill.x}px 0" aria-hidden="true"></span>
  <RadioGroup.Root {value} onValueChange={(v) => (value = v as T)} orientation="horizontal" aria-label={label} class="flex">
    {#each options as o (o.id)}
      <RadioGroup.Item
        value={o.id}
        class="relative flex h-8 items-center gap-1.5 rounded-[9px] px-3 text-[13px] font-semibold text-muted transition-colors hover:text-ink data-[state=checked]:text-ink"
      >
        {o.label}{#if o.count !== undefined}<span class="font-medium text-muted"><Count value={o.count} /></span>{/if}
      </RadioGroup.Item>
    {/each}
  </RadioGroup.Root>
</div>

<style>
  .pill {
    position: absolute;
    left: 0;
    top: 3px;
    height: 32px;
    border-radius: 9px;
    background: #fff;
    box-shadow:
      0 1px 2px rgb(26 26 60 / 0.12),
      0 2px 6px rgb(26 26 60 / 0.06);
  }
  .pill.ready {
    transition:
      translate 0.5s var(--spring),
      width 0.5s var(--spring);
  }
</style>
