<script lang="ts">
  let { value, onchange, text, label, min, max, step = 0.05, id, disabled = false, describedby }: { value: number; onchange: (n: number) => void; text: string; label: string; min: number; max: number; step?: number; id?: string; disabled?: boolean; describedby?: string } = $props()
  const at = $derived(((value - min) / (max - min || 1)) * 100)
</script>

<div class="flex items-center gap-3">
  <input {id} type="range" {min} {max} {step} {value} {disabled} aria-label={label} aria-valuetext={text} aria-describedby={describedby} style="--at:{at}%" oninput={(e) => onchange(Math.round(e.currentTarget.valueAsNumber * 100) / 100)} />
  <span class="num min-w-14 text-right text-sm">{text}</span>
</div>

<style>
  input {
    flex: 1;
    min-width: 0;
    height: 1.75rem;
    appearance: none;
    background: linear-gradient(90deg, var(--c-blue) var(--at), var(--c-press) 0) center / 100% 0.25rem no-repeat;
    border-radius: 99rem;
  }
  input:disabled {
    opacity: 0.55;
  }
  input::-webkit-slider-thumb {
    appearance: none;
    width: 1.25rem;
    height: 1.25rem;
    border-radius: 99rem;
    background: #fff;
    box-shadow:
      0 0 0 0.5px rgb(0 0 0 / 0.12),
      0 1px 4px rgb(0 0 0 / 0.28);
    transition: scale var(--move) var(--spring);
  }
  input::-moz-range-thumb {
    width: 1.25rem;
    height: 1.25rem;
    border: 0;
    border-radius: 99rem;
    background: #fff;
    box-shadow:
      0 0 0 0.5px rgb(0 0 0 / 0.12),
      0 1px 4px rgb(0 0 0 / 0.28);
  }
  input:active::-webkit-slider-thumb {
    scale: 1.15;
  }
</style>
