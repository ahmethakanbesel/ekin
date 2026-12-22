<script lang="ts">
  import { slide } from "svelte/transition"
  import Undo from "@lucide/svelte/icons/rotate-ccw"
  import type { Credential } from "@/api/client"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { ms } from "@/lib/motion"
  import { useQuery } from "@/lib/query"
  import { useRetained } from "@/lib/retained.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { credentialsQuery, useUpdateCredentials } from "@/queries/system"
  import Badge from "@/ui/Badge.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Pick from "@/ui/Pick.svelte"
  import Skel from "@/ui/Skel.svelte"
  /** Keys and settings for the services this installation uses. Secrets never come back from the server. */
  let { checks }: { checks?: { name: string; detail: string }[] } = $props()
  const t = m.system
  const GROUPS = [
    { id: "claude", keys: ["claudeOauthToken", "claudeModel"] },
    { id: "stock", keys: ["pexelsApiKey"] },
    { id: "decisions", keys: ["openrouterApiKey", "decisionModel"] },
    { id: "email", keys: ["smtpHost", "smtpPort", "smtpUsername", "smtpPassword", "smtpFrom", "smtpTls"] },
    { id: "youtube", keys: ["youtubeClientId", "youtubeClientSecret"] },
    { id: "openseo", keys: ["openseoApiKey", "openseoUrl"] },
    { id: "speech", keys: ["elevenlabsApiKey"] },
  ]
  const known = new Set(GROUPS.flatMap((g) => g.keys))
  const query = useQuery(credentialsQuery)
  const save = useUpdateCredentials()
  const all = $derived<Credential[]>(query.data ?? [])
  const groups = $derived([...GROUPS.map((g) => ({ id: g.id, rows: g.keys.flatMap((k) => all.find((c) => c.key === k) ?? []) })), { id: "other", rows: all.filter((c) => !known.has(c.key)) }].filter((g) => g.rows.length))
  let drafts = $state<Record<string, string>>({})
  const start = (c: Credential) => (c.secret ? "" : (c.value ?? ""))
  const changed = $derived(all.filter((c) => (drafts[c.key] ?? start(c)).trim() !== start(c).trim()))
  const problem = (c: Credential) => {
    const s = c.key === "smtpPort" ? drafts[c.key]?.trim() : ""
    return s && !(/^\d+$/.test(s) && +s >= 1 && +s <= 65535) ? t.wholeRange(1, 65535) : undefined
  }
  const redirect = $derived(/redirect URI (\S+)/.exec(checks?.find((c) => c.name.toLowerCase().startsWith("youtube"))?.detail ?? "")?.[1])
  async function submit(e: Event) {
    e.preventDefault()
    if (!changed.length || all.some(problem)) return
    const values = Object.fromEntries(changed.map((c) => [c.key, drafts[c.key]!.trim()]))
    try {
      await save.mutateAsync(values)
      for (const k in values) delete drafts[k]
      toast.success(t.credentialsSaved(Object.keys(values).length))
    } catch {
      // shown in the bar
    }
  }
  let removing = $state.raw<Credential | null>(null)
  const target = useRetained(() => removing)
  async function remove() {
    const c = target.current!
    try {
      await save.mutateAsync({ [c.key]: "" })
      delete drafts[c.key]
      toast.success(t.removedSaved(c.label))
    } catch (err) {
      toast.error(errorMessage(err))
      return false
    }
  }
</script>

<Panel wide id="credentials" title={t.credentialsTitle} description={t.credentialsDescription}>
  {#if query.isPending}<Skel rows={6} />
  {:else if query.isError}<Failed error={query.error} retry={() => query.refetch()} />
  {:else}
    <form novalidate onsubmit={submit} autocomplete="off">
      {#each groups as g (g.id)}
        <section class="@container mt-7 first:mt-0">
          <h3>{t.credentialGroups[g.id]}</h3>
          {#if g.id === "youtube" && redirect}<p class="mt-0.5 text-sm text-muted">{t.youtubeRedirect} <code class="text-xs break-all text-ink">{redirect}</code></p>{/if}
          {#if g.id === "openseo"}<p class="mt-0.5 text-sm text-muted">{t.openseoHint}</p>{/if}
          <div class="rows mt-1">
            {#each g.rows as c (c.key)}
              {const error = $derived(problem(c))}
              <div class="grid gap-x-8 gap-y-2 py-3.5 @xl:grid-cols-[minmax(0,1fr)_minmax(13rem,22rem)]">
                <div class="min-w-0"><p class="flex flex-wrap items-center gap-2"><label for="cred-{c.key}" class="font-medium">{c.label}</label><Badge text={c.source === "env" ? t.credentialSource.env(c.env) : t.credentialSource[c.source]} tone={c.source === "settings" ? "success" : c.source === "env" ? "neutral" : "muted"} /></p><p class="truncate font-mono text-xs text-muted" title={c.env}>{c.source === "env" ? "" : c.env}{c.secret && c.value ? ` ${c.value}` : ""}</p></div>
                <div class="min-w-0">
                  <div class="flex gap-1.5">
                    {#if c.key === "smtpTls"}<Pick id="cred-{c.key}" value={drafts[c.key] ?? start(c)} disabled={save.isPending} options={[{ value: "", text: t.tlsNotSet }, ...(["starttls", "tls", "none"] as const).map((x) => ({ value: x as string, text: t.tlsOptions[x]! }))]} onpick={(x) => (drafts[c.key] = x)} />
                    {:else}<input id="cred-{c.key}" class="input" type={c.secret ? "password" : "text"} autocomplete={c.secret ? "new-password" : "off"} spellcheck="false" inputmode={c.key === "smtpPort" ? "numeric" : undefined} placeholder={c.secret ? (c.source === "unset" ? t.secretSet : t.secretKeep) : undefined} aria-invalid={!!error || undefined} disabled={save.isPending} value={drafts[c.key] ?? start(c)} oninput={(e) => (drafts[c.key] = e.currentTarget.value)} />{/if}
                    {#if c.source === "settings"}<button type="button" class="btn btn-bare btn-icon text-muted" aria-label="{t.removeSaved}: {c.label}" title={t.removeSaved} disabled={save.isPending} onclick={() => (removing = c)}><Undo /></button>{/if}
                  </div>
                  {#if error}<p class="mt-1 text-sm text-red">{error}</p>{/if}
                </div>
              </div>
            {/each}
          </div>
        </section>
      {/each}
      <div class="sticky bottom-4 z-20 mt-4" aria-live="polite">
        {#if changed.length}<div class="float flex flex-wrap items-center gap-3 rounded-2xl! py-3 pr-3 pl-5" transition:slide={{ duration: ms(240) }}><p class="flex-1 basis-40 text-sm">{t.unsavedChanges(changed.length)}{#if save.error}<span class="block text-red">{errorMessage(save.error)}</span>{/if}</p><button type="button" class="btn btn-bare" onclick={() => (drafts = {})}>{m.settings.discard}</button><button class="btn btn-ink" disabled={save.isPending}>{save.isPending ? m.common.saving : m.common.save}</button></div>{/if}
      </div>
    </form>
  {/if}
</Panel>
<Confirm open={!!removing} title={t.removeSavedTitle(target.current?.label ?? "")} body={t.removeSavedBody(target.current?.env ?? "")} action={t.removeSavedConfirm} run={remove} onclose={() => (removing = null)} />
