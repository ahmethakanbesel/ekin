<script lang="ts">
  import { Switch } from "bits-ui";
  let { checked = $bindable(false), label }: { checked: boolean; label: string } = $props();
</script>

<Switch.Root bind:checked aria-label={label} class="sw">
  <Switch.Thumb class="th" />
</Switch.Root>

<style>
  :global(.sw) {
    width: 42px;
    height: 26px;
    padding: 2px;
    border-radius: 99px;
    flex-shrink: 0;
    background: light-dark(#8f8a84, #57524c);
    transition: background-color 0.25s;
  }
  :global(.sw[data-state="checked"]) {
    background: light-dark(#345ca8, #6a9fe0);
  }
  :global(.th) {
    display: block;
    width: 22px;
    height: 22px;
    border-radius: 99px;
    background: #fff;
    box-shadow: 0 1px 3px rgb(0 0 0 / 0.25);
    transition:
      translate var(--move) var(--spring),
      width 0.2s;
  }
  :global(.sw:active .th) {
    width: 26px;
  }
  :global(.th[data-state="checked"]) {
    translate: 16px 0;
  }
  :global(.sw:active .th[data-state="checked"]) {
    translate: 12px 0;
  }
</style>
