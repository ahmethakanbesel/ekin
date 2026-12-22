<script lang="ts">
  import { useWorkspace } from "@/features/workspaces/context"
  import { useQuery } from "@/lib/query"
  import { voiceSettingsQuery, voicesQuery } from "@/queries/voice"
  import Failed from "@/ui/Failed.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Narrator from "./Narrator.svelte"
  import { enginesFor, voiceLanguages } from "./model"
  const w = useWorkspace()
  const engines = useQuery(voicesQuery)
  const settings = useQuery(() => voiceSettingsQuery(w.id))
</script>

{#if engines.isError || settings.isError}<Failed error={engines.error ?? settings.error} retry={() => { void engines.refetch(); void settings.refetch() }} />
{:else if !engines.data || !settings.data}<Skel rows={7} />
{:else}
  {#each voiceLanguages(engines.data) as lang (lang)}
    {#key JSON.stringify([settings.data.languages[lang], settings.data.lexicon[lang]])}<Narrator {lang} engines={enginesFor(engines.data, lang)} settings={settings.data} />{/key}
  {/each}
{/if}
