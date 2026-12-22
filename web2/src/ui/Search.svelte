<script lang="ts">
  import Search from "@lucide/svelte/icons/search"
  /** A search box over a server-side list: reports the trimmed text once typing pauses. */
  let { value, onchange, label, placeholder }: { value: string; onchange: (q: string) => void; label: string; placeholder: string } = $props()
  // svelte-ignore state_referenced_locally
  let text = $state(value)
  $effect(() => {
    // Changed from outside (a link, Back): replaces what is typed.
    const v = value
    if (v !== timerless(text)) text = v
  })
  const timerless = (s: string) => (pending ? value : s.trim())
  let pending = false
  let timer = 0
  function typed(v: string) {
    text = v
    pending = true
    clearTimeout(timer)
    timer = window.setTimeout(() => {
      pending = false
      if (text.trim() !== value) onchange(text.trim())
    }, 300)
  }
  $effect(() => () => clearTimeout(timer))
</script>

<label class="relative block w-full max-w-72 min-w-44">
  <Search class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-muted" />
  <input type="search" class="input min-h-9 py-1.5! pl-9.5!" aria-label={label} {placeholder} bind:value={() => text, typed} onkeydown={(e) => { if (e.key === "Escape" && text) { e.preventDefault(); typed("") } }} />
</label>
