<script lang="ts">
  import { Switch } from "bits-ui"
  let { checked, onchange, label, id, disabled = false, describedby }: { checked: boolean; onchange: (on: boolean) => void; label?: string; id?: string; disabled?: boolean; describedby?: string } = $props()
</script>

<Switch.Root {id} bind:checked={() => checked, (v) => onchange(v)} aria-label={label} aria-describedby={describedby} {disabled} class="sw">
  <Switch.Thumb class="th" />
</Switch.Root>

<style>
  :global(.sw) {
    width: 2.625rem;
    height: 1.625rem;
    padding: 0.125rem;
    border-radius: 99rem;
    flex-shrink: 0;
    background: light-dark(#8a8f9c, #4a4e59);
    transition: background-color 0.25s;
  }
  :global(.sw:disabled) {
    opacity: 0.5;
  }
  :global(.sw[data-state="checked"]) {
    background: light-dark(#2f6bf0, #4a7dfa);
  }
  :global(.th) {
    display: block;
    width: 1.375rem;
    height: 1.375rem;
    border-radius: 99rem;
    background: #fff;
    box-shadow: 0 1px 3px rgb(0 0 0 / 0.25);
    transition:
      translate var(--move) var(--spring),
      width 0.2s;
  }
  :global(.sw:active .th) {
    width: 1.625rem;
  }
  :global(.th[data-state="checked"]) {
    translate: 1rem 0;
  }
  :global(.sw:active .th[data-state="checked"]) {
    translate: 0.75rem 0;
  }
</style>
