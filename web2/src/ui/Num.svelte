<script lang="ts">
  /** A whole number kept as typed text, so the field can be empty for a moment. */
  let { value, onchange, id, label, min, max, step = 1, placeholder, invalid = false, describedby, disabled = false, onblur, class: cls = "max-w-36" }: { value: string; onchange: (v: string) => void; id?: string; label?: string; min?: number; max?: number; step?: number; placeholder?: string; invalid?: boolean; describedby?: string; disabled?: boolean; onblur?: () => void; class?: string } = $props()
</script>

<input {id} type="number" inputmode="numeric" class={["input num", cls]} {value} {min} {max} {step} {placeholder} {disabled} aria-label={label} aria-invalid={invalid || undefined} aria-describedby={describedby} oninput={(e) => onchange(e.currentTarget.value)} {onblur} />
