<script lang="ts">
  import type { DeliverableKind, Template } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { workspaceProductionQuery } from "@/queries/production"
  import { templatesQuery } from "@/queries/templates"
  import Pick from "@/ui/Pick.svelte"
  import Setting from "@/ui/Setting.svelte"
  import Card from "./Card.svelte"
  import { fitsKinds, NO_TEMPLATE } from "./model"
  /**
   * The house style, as a setting. A pipeline or a request may follow the
   * workspace ("") or take none at all; for the workspace itself (`top`), "" is none.
   */
  let { value, onchange, kinds, top = false, label = m.templates.picker.label, hint = m.templates.picker.hint, dirty = false, readOnly = false }: { value: string; onchange: (id: string) => void; kinds: DeliverableKind[]; top?: boolean; label?: string; hint?: string; dirty?: boolean; readOnly?: boolean } = $props()
  const w = useWorkspace()
  const p = m.templates.picker
  const list = useQuery(() => templatesQuery(w.id))
  const defaults = useQuery(() => ({ ...workspaceProductionQuery(w.id), enabled: !top }))
  const all = $derived<Template[]>(list.data ?? [])
  const byId = $derived(new Map(all.map((t) => [t.id, t])))
  const theirs = $derived(top ? undefined : defaults.data?.templateId)
  const inherited = $derived(theirs ? { value: byId.get(theirs)?.name ?? p.unknown, source: w.ws.name } : { value: p.none, source: m.settings.layers.builtIn })
  const chosen = $derived(value && value !== NO_TEMPLATE ? value : "")
  const selected = $derived(byId.get(chosen))
  const unfit = $derived(!!selected && !fitsKinds(selected, kinds))
  const FROM = "__inherit"
  const options = $derived([
    { value: FROM, text: m.settings.inheritOption(inherited.value) },
    ...(top ? [] : [{ value: NO_TEMPLATE, text: p.none }]),
    ...all.filter((t) => fitsKinds(t, kinds)).map((t) => ({ value: t.id, text: t.name })),
    // A choice that no longer suits the outputs, or is gone, still shows as what it is.
    ...(unfit ? [{ value: chosen, text: selected!.name, hint: p.unfitOption }] : []),
    ...(chosen && list.isSuccess && !selected ? [{ value: chosen, text: p.unknown }] : []),
  ])
</script>

<Setting {label} hint="{list.isError ? p.loadFailed : hint} " {inherited} set={value !== ""} {dirty} {readOnly} onreset={() => onchange("")} error={unfit ? p.unfit : undefined}>
  {#snippet more()}<a class="link" href={w.href("templates")}>{p.browse}</a>{/snippet}
  {#snippet children({ id, describedby })}
    <Pick {id} {describedby} disabled={readOnly} invalid={unfit} value={value || FROM} {options} onpick={(v) => onchange(v === FROM ? "" : v)} class={value ? "" : "text-muted"}>
      {#snippet item(o)}{const t = $derived(byId.get(o.value))}<span class="flex items-center gap-2">{#if t}<Card template={t} size="mini" />{/if}<span class="truncate">{o.text}</span></span>{/snippet}
    </Pick>
  {/snippet}
</Setting>
