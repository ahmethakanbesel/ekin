<script lang="ts">
  import { untrack } from "svelte"
  import Plus from "@lucide/svelte/icons/plus"
  import X from "@lucide/svelte/icons/x"
  import type { VisibilitySettings } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { useSaveVisibility } from "@/queries/visibility"
  import Banner from "@/ui/Banner.svelte"
  import Choice from "@/ui/Choice.svelte"
  import Note from "@/ui/Note.svelte"
  import Num from "@/ui/Num.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Row from "@/ui/Row.svelte"
  import Save from "@/ui/Save.svelte"
  import Text from "@/ui/Text.svelte"
  let { initial: i, onsaved }: { initial: VisibilitySettings; onsaved: () => void } = $props()
  const w = useWorkspace()
  const t = m.visibility.settings
  const save = untrack(() => useSaveVisibility(w.id))
  const list = (s: string) => s.split(/[\n,]/).map((x) => x.trim()).filter(Boolean)
  const form = untrack(() => useForm({
    initial: { name: i.brand.name, aliases: (i.brand.aliases ?? []).join(", "), domain: i.brand.domain ?? "", competitors: i.competitors.map((c) => ({ name: c.name, domain: c.domain ?? "" })), models: i.models.join("\n"), schedule: i.schedule ?? "weekly", cap: String(i.monthlyCap ?? 500) },
    async submit(v) {
      try {
        await save.mutateAsync({
          brand: { name: v.name.trim(), aliases: list(v.aliases), domain: v.domain.trim() || undefined },
          competitors: v.competitors.filter((c) => c.name.trim()).map((c) => ({ name: c.name.trim(), domain: c.domain.trim() || undefined })),
          models: list(v.models),
          schedule: v.schedule,
          monthlyCap: Number.parseInt(v.cap, 10) || undefined,
        })
        toast.success(t.saved)
        onsaved()
      } catch {
        // shown in the form
      }
    },
  }))
  const v = form.values
</script>

{#if !w.canManage}<Note text={t.readOnly} />{/if}
<form novalidate onsubmit={form.submit}>
  <fieldset disabled={!w.canManage}>
    <Panel title={t.brand}>
      <div class="grid gap-5">
        <div class="grid items-start gap-5 sm:grid-cols-2"><Text {form} name="name" label={t.name} hint={t.nameHint} /><Text {form} name="domain" label={t.domain} hint={t.domainHint} placeholder="example.com" /></div>
        <Text {form} name="aliases" label={t.aliases} hint={t.aliasesHint} />
      </div>
    </Panel>
    <Panel title={t.competitors} description={t.competitorsHint}>
      <div class="grid gap-2">
        {#each v.competitors as c, n (n)}<div class="flex gap-2"><input class="input" aria-label="{t.competitorName} {n + 1}" placeholder={t.competitorName} bind:value={c.name} /><input class="input" aria-label="{t.competitorDomain} {n + 1}" placeholder="competitor.com" bind:value={c.domain} /><button type="button" class="btn btn-bare btn-icon text-muted" aria-label="{t.removeCompetitor}: {c.name}" title={t.removeCompetitor} onclick={() => v.competitors.splice(n, 1)}><X /></button></div>{/each}
        {#if v.competitors.length < 10}<button type="button" class="btn btn-quiet btn-sm justify-self-start" onclick={() => v.competitors.push({ name: "", domain: "" })}><Plus />{t.addCompetitor}</button>{/if}
      </div>
    </Panel>
    <Panel title={t.checks}>
      <div class="grid gap-5">
        <Text {form} name="models" rows={4} label={t.models} hint={t.modelsHint} />
        <Row label={t.schedule}><Choice name={t.schedule} value={v.schedule} options={(["weekly", "daily", "off"] as const).map((s) => ({ value: s, text: t.schedules[s] }))} onpick={(s) => (v.schedule = s)} /></Row>
        <Row label={t.cap} hint={t.capHint}>{#snippet children(x)}<Num {...x} class="max-w-32" min={0} value={v.cap} onchange={(s) => (v.cap = s)} />{/snippet}</Row>
        {#if save.isError}<Banner title={errorMessage(save.error)} />{/if}
        {#if w.canManage}<Save always dirty={form.dirty} saving={form.submitting} text={t.save} />{/if}
      </div>
    </Panel>
  </fieldset>
</form>
