<script lang="ts" generics="V extends string">
  /** One of a few options, all visible. With `cards`, each explains itself in its own box. */
  let { value, onpick, options, name, cards = false, column = false, disabled = false }: { value: V; onpick: (v: V) => void; options: { value: V; text: string; hint?: string; disabled?: boolean }[]; name: string; cards?: boolean; column?: boolean; disabled?: boolean } = $props()
  const uid = $props.id()
</script>

<div role="radiogroup" aria-label={name} class={cards ? "grid gap-2.5 sm:grid-cols-2" : ["flex gap-x-6 gap-y-2.5", column ? "flex-col" : "flex-wrap"]}>
  {#each options as o (o.value)}
    <label class={["flex gap-2.5", cards ? "rounded-xl border border-line bg-surface p-4 transition-[border-color,background-color] has-checked:border-blue-ink has-checked:bg-blue-soft has-focus-visible:outline-2 has-focus-visible:outline-blue-ink" : "items-start", o.disabled || disabled ? "opacity-50" : "cursor-pointer"]}>
      <input type="radio" class="mt-[0.1875rem] size-4.25 shrink-0 outline-none" name={uid} value={o.value} checked={value === o.value} disabled={o.disabled || disabled} onchange={() => onpick(o.value)} />
      <span class="min-w-0"><span class={cards ? "font-medium" : ""}>{o.text}</span>{#if o.hint}<span class="block text-sm text-muted">{o.hint}</span>{/if}</span>
    </label>
  {/each}
</div>
