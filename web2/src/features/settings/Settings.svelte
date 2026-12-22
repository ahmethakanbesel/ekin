<script lang="ts">
  import { announceReturn } from "@/features/publishing/youtube-return"
  import { untrack } from "svelte"
  import Library from "@/features/library/SaveKinds.svelte"
  import Members from "@/features/members/Members.svelte"
  import Publishing from "@/features/publishing/Publishing.svelte"
  import OpenSeo from "@/features/seo/OpenSeo.svelte"
  import PostHog from "@/features/seo/PostHog.svelte"
  import Profile from "@/features/seo/Profile.svelte"
  import Wallet from "@/features/seo/Wallet.svelte"
  import SiteSetup from "@/features/site/SiteSetup.svelte"
  import Voice from "@/features/voice/Voice.svelte"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { meQuery } from "@/queries/auth"
  import Empty from "@/ui/Empty.svelte"
  import Note from "@/ui/Note.svelte"
  import General from "./General.svelte"
  import Production from "./Production.svelte"
  let { section }: { section: string } = $props()
  const w = useWorkspace()
  const me = useQuery(meQuery)
  const t = m.settings
  const SECTIONS = ["general", "production", "voice", "publishing", "library", "seo", "site", "members"] as const
  const at = $derived(SECTIONS.find((s) => s === section))
  untrack(() => announceReturn(w.id))
  const locked = $derived(
    w.canManage || !at ? undefined
    : at === "general" || at === "production" ? m.workspace.readOnlyHint
    : at === "voice" ? (w.canEdit ? m.voice.readOnlyHint : m.voice.readOnlyViewer)
    : at === "publishing" ? m.workspace.publishingReadOnly
    : at === "members" ? m.members.manageHint
    : undefined
  )
</script>

<div class="page max-w-[88rem]! grid grid-cols-1 gap-x-12 gap-y-6 lg:grid-cols-[11rem_minmax(0,1fr)] 2xl:grid-cols-[13rem_minmax(0,1fr)]">
  <div class="lg:sticky lg:top-9 lg:self-start">
    <p class="mb-3 text-[1.0625rem] font-semibold">{t.title}</p>
    <nav aria-label={t.sectionsLabel} class="scroll -mx-1 p-1 [scrollbar-width:none]">
      <ul class="flex gap-1 lg:flex-col">
        {#each SECTIONS as s (s)}<li><a href={w.href(`settings/${s}`)} aria-current={s === at ? "page" : undefined} class="block rounded-[0.6875rem] px-3 py-1.5 font-medium whitespace-nowrap text-muted transition-colors hover:bg-fill hover:text-ink aria-[current=page]:bg-blue-soft aria-[current=page]:text-blue-ink">{t.sections[s].title}</a></li>{/each}
      </ul>
    </nav>
    <p class="mt-6 px-3 text-sm text-muted max-lg:hidden">{me.data?.isAdmin ? t.serverNoteAdmin : t.serverNote} <a class="link" href="/system">{t.serverLink}</a></p>
  </div>
  <div class="min-w-0">
    {#if !at}<Empty title={m.errors.notFoundTitle} body={m.errors.notFoundBody} />
    {:else}
      <header class="mb-7"><h1 class="text-[1.75rem] leading-tight outline-none" tabindex="-1">{t.sections[at].title}</h1><p class="mt-1.5 max-w-[46rem] text-muted">{t.sections[at].description}</p></header>
      {#if locked}<Note text={locked} />{/if}
      <div>
      {#if at === "general"}{#key w.ws.updatedAt}<General />{/key}
      {:else if at === "production"}<Production />
      {:else if at === "voice"}<Voice />
      {:else if at === "publishing"}<Publishing />
      {:else if at === "library"}<Library />
      {:else if at === "seo"}{#if w.canManage}<OpenSeo /><Wallet /><PostHog />{/if}<Profile />
      {:else if at === "site"}<SiteSetup />
      {:else}<Members />{/if}
      </div>
    {/if}
    <p class="mt-10 text-sm text-muted lg:hidden">{me.data?.isAdmin ? t.serverNoteAdmin : t.serverNote} <a class="link" href="/system">{t.serverLink}</a></p>
  </div>
</div>
