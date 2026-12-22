<script lang="ts">
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { meQuery } from "@/queries/auth"
  import { profilesQuery } from "@/queries/system"
  import Banner from "@/ui/Banner.svelte"
  /** Says when a host takes no work, to the people who can change that. */
  const me = useQuery(meQuery)
  const hosts = useQuery(() => ({ ...profilesQuery(), enabled: !!me.data?.isAdmin, refetchInterval: 15_000 }))
  const t = m.jobs.throttle
</script>

{#each hosts.data?.profiles.filter((p) => p.paused) ?? [] as p (p.name)}
  <div class="mb-4" role="status"><Banner tone="warning" title={p.name === hosts.data!.current ? t.pausedHere(p.name) : t.pausedRemote(p.name)}>{#snippet action()}<a class="btn btn-quiet btn-sm" href="/system#profiles">{t.change}</a>{/snippet}</Banner></div>
{/each}
