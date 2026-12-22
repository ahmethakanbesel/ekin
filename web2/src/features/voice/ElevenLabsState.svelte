<script lang="ts">
  import type { ElevenLabsAccount } from "@/api/client"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { meQuery } from "@/queries/auth"
  let { account }: { account: ElevenLabsAccount } = $props()
  const me = useQuery(meQuery)
  const t = m.voice.elevenlabs
</script>

{#if !account.configured}<p class="text-sm">{t.notConfigured} {#if me.data?.isAdmin}<a class="link" href="/system#credentials">{t.addKey}</a>{:else}{t.askAdmin}{/if}</p>
{:else if account.error}<p class="text-sm text-red">{t.failed}</p><p class="text-xs break-words text-muted">{account.error}</p>{/if}
