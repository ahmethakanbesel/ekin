<script lang="ts" generics="T extends object">
  import type { HTMLInputAttributes } from "svelte/elements"
  import type { Form } from "@/lib/form.svelte"
  import Row from "./Row.svelte"
  /** A text field bound to one value of a form. */
  let { form, name, label, hint, optional, rows, ...rest }: { form: Form<T>; name: keyof T & string; label?: string; hint?: string; optional?: string; rows?: number } & Omit<HTMLInputAttributes, "form" | "name"> = $props()
  // svelte-ignore state_referenced_locally
  const v = form.values as Record<string, unknown>
</script>

<Row {label} {hint} {optional} error={form.error(name)}>
  {#snippet children({ id, describedby, invalid })}
    {#if rows}<textarea {id} {rows} class="input" aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={() => v[name] as string, (x) => (v[name] = x)} onblur={() => form.touch(name)} placeholder={rest.placeholder} disabled={rest.disabled} maxlength={rest.maxlength} lang={rest.lang}></textarea>
    {:else}<input {id} {name} class="input" aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={() => v[name] as string, (x) => (v[name] = x)} onblur={() => form.touch(name)} {...rest} />{/if}
  {/snippet}
</Row>
