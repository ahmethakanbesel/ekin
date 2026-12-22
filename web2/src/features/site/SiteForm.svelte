<script lang="ts">
  import { untrack } from "svelte"
  import type { SiteOverview, SiteSchedule } from "@/api/client"
  import { toInt } from "@/features/pipelines/model"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { useSaveSite } from "@/queries/site"
  import Banner from "@/ui/Banner.svelte"
  import Note from "@/ui/Note.svelte"
  import Num from "@/ui/Num.svelte"
  import Pick from "@/ui/Pick.svelte"
  import Row from "@/ui/Row.svelte"
  import Save from "@/ui/Save.svelte"
  import Text from "@/ui/Text.svelte"
  let { overview }: { overview: SiteOverview } = $props()
  const w = useWorkspace()
  const t = m.site.card
  const save = untrack(() => useSaveSite(w.id))
  function goodUrl(s: string) {
    const u = URL.parse?.(s.trim()) ?? (URL.canParse(s.trim()) ? new URL(s.trim()) : null)
    return !!u && /^https?:$/.test(u.protocol) && !!u.host && !u.search && !u.hash
  }
  const form = untrack(() => useForm({
    initial: { url: overview.site?.url ?? "", maxPages: String(overview.site?.maxPages ?? 500), schedule: overview.site?.schedule ?? ("weekly" as SiteSchedule), build: overview.site?.build ?? "" },
    validate: (v) => {
      const n = toInt(v.maxPages)
      return { url: goodUrl(v.url) ? undefined : t.urlInvalid, maxPages: n !== undefined && n >= 1 && n <= 5000 ? undefined : t.maxPagesInvalid, build: v.build.length > 1000 ? t.buildInvalid : undefined }
    },
    async submit(v) {
      const before = overview.latestCrawl?.id
      try {
        const out = await save.mutateAsync({ url: v.url.trim(), maxPages: toInt(v.maxPages), schedule: v.schedule, build: v.build.trim() })
        toast.success(out.latestCrawl && out.latestCrawl.id !== before ? t.savedCrawling : t.saved)
      } catch {
        // shown in the form
      }
    },
  }))
</script>

{#if !w.canManage}<Note text={t.readOnly} />{/if}
<form novalidate onsubmit={form.submit}>
  <fieldset disabled={!w.canManage} class="grid gap-5">
    <Text {form} name="url" type="url" label={t.url} hint={t.urlHint} placeholder={t.urlPlaceholder} autocomplete="off" spellcheck="false" />
    <div class="grid items-start gap-5 sm:grid-cols-2">
      <Row label={t.maxPages} hint={t.maxPagesHint} error={form.error("maxPages")}>{#snippet children(x)}<Num {...x} min={1} max={5000} value={form.values.maxPages} onchange={(s) => (form.values.maxPages = s)} onblur={() => form.touch("maxPages")} />{/snippet}</Row>
      <Row label={t.schedule}>{#snippet children({ id })}<Pick {id} disabled={!w.canManage} value={form.values.schedule} options={(["weekly", "daily", "off"] as const).map((s) => ({ value: s, text: t.schedules[s] }))} onpick={(s) => (form.values.schedule = s as SiteSchedule)} />{/snippet}</Row>
    </div>
    <Text {form} name="build" label={t.build} hint={t.buildHint} placeholder={t.buildPlaceholder} autocomplete="off" spellcheck="false" />
    {#if save.isError}<Banner title={errorMessage(save.error)} />{/if}
    {#if w.canManage}<Save always dirty={form.dirty} saving={form.submitting} text={t.save} />{/if}
  </fieldset>
</form>
