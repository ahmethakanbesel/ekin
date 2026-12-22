<script lang="ts">
  import Plus from "@lucide/svelte/icons/plus"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { useQuery } from "@/lib/query"
  import { toast } from "@/lib/toast.svelte"
  import { profilesQuery, useSaveProfile } from "@/queries/system"
  import Banner from "@/ui/Banner.svelte"
  import Dialog from "@/ui/Dialog.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Text from "@/ui/Text.svelte"
  import Host from "./Host.svelte"
  /** How much work each machine takes, and how hard it works. */
  const t = m.system
  const query = useQuery(profilesQuery)
  const save = useSaveProfile()
  const current = $derived(query.data?.current)
  const hosts = $derived((query.data?.profiles ?? []).toSorted((a, b) => Number(b.name === current) - Number(a.name === current) || a.name.localeCompare(b.name)))
  let creating = $state(false)
  const form = useForm({
    initial: { name: "" },
    validate: ({ name }) => ({ name: !/^[a-z0-9][a-z0-9-]{0,31}$/.test(name.trim().toLowerCase()) ? t.nameInvalid : hosts.some((h) => h.name === name.trim().toLowerCase()) ? t.nameTaken : undefined }),
    async submit(v) {
      const name = v.name.trim().toLowerCase()
      try {
        await save.mutateAsync({ ...hosts[0]!, name })
        toast.success(t.created(name))
        creating = false
      } catch {
        // shown in the dialog
      }
    },
  })
</script>

<Panel wide id="profiles" title={t.profilesTitle} description={t.profilesDescription}>
  {#snippet aside()}{#if hosts.length}<button class="btn btn-quiet" onclick={() => { form.reset({ name: "" }); save.reset(); creating = true }}><Plus />{t.newProfile}</button>{/if}{/snippet}
  {#if query.isPending}<Skel rows={6} />
  {:else if query.isError}<Failed error={query.error} retry={() => query.refetch()} />
  {:else}<div class="grid gap-5">{#each hosts as h (JSON.stringify(h))}<Host profile={h} current={h.name === current} />{/each}</div>{/if}
</Panel>
<Dialog bind:open={creating} size="sm" title={t.newProfileTitle} description={t.newProfileDescription(hosts[0]?.name ?? "")}>
  <form id="new-host" novalidate onsubmit={form.submit} class="grid gap-4"><Text {form} name="name" label={t.name} hint={t.nameHint} placeholder="mac-mini" maxlength={32} autocomplete="off" spellcheck="false" />{#if save.error}<Banner title={errorMessage(save.error)} />{/if}</form>
  {#snippet footer()}<button class="btn btn-bare" onclick={() => (creating = false)}>{m.common.cancel}</button><button class="btn btn-ink" form="new-host" disabled={form.submitting}>{form.submitting ? m.common.creating : m.common.create}</button>{/snippet}
</Dialog>
