<script lang="ts" generics="T extends string">
  import { RadioGroup } from "bits-ui";
  import Count from "./Count.svelte";

  let {
    value = $bindable(),
    options,
    label,
  }: { value: T; options: { id: T; label: string; count?: number }[]; label: string } = $props();
</script>

<RadioGroup.Root {value} onValueChange={(v) => (value = v as T)} orientation="horizontal" aria-label={label} class="flex border-b-[3px] border-soil">
  {#each options as o (o.id)}
    <RadioGroup.Item value={o.id} class="choice">
      {o.label}{#if o.count !== undefined}&nbsp;<Count value={o.count} />{/if}
    </RadioGroup.Item>
  {/each}
</RadioGroup.Root>

<style>
  :global(.choice) {
    height: 34px;
    padding-inline: 11px;
    border-radius: 0 10px 0 0;
    font-size: 15px;
    font-weight: 700;
    white-space: nowrap;
    background: linear-gradient(var(--color-soil), var(--color-soil)) 0 100% / 100% 0% no-repeat;
    transition:
      background-size 0.36s var(--grow),
      color 0.16s;
  }
  :global(.choice:hover) {
    background-size: 100% 12%;
  }
  :global(.choice[data-state="checked"]) {
    background-size: 100% 100%;
    color: #fff;
  }
</style>
