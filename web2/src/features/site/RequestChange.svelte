<script lang="ts">
  import { untrack } from "svelte"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { go } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { claimableFindings, useRequestChange } from "@/queries/site"
  import Banner from "@/ui/Banner.svelte"
  import Dialog from "@/ui/Dialog.svelte"
  import Row from "@/ui/Row.svelte"
  import { ruleText } from "./rules"
  /** Asks for a change to the site: a rule's open findings, or whatever is described. It comes back for review. */
  let { open = $bindable(false), rule, initial = "" }: { open: boolean; rule?: string; initial?: string } = $props()
  const w = useWorkspace()
  const t = m.site.change
  const request = untrack(() => useRequestChange(w.id))
  let text = $state("")
  let error = $state<string>()
  let busy = $state(false)
  const long = $derived(text.length > 5000)
  const missing = $derived(!rule && !text.trim())
  const id = $props.id()
  $effect(() => { if (open) untrack(() => { text = initial; error = undefined }) })
  async function submit(e: Event) {
    e.preventDefault()
    if (busy || long || missing) return
    busy = true
    error = undefined
    try {
      const findings = rule ? await claimableFindings(w.id, rule) : undefined
      if (findings && !findings.length) return void (error = t.nothingToFix)
      const story = await request.mutateAsync({ findingIds: findings?.map((f) => f.id), instructions: text.trim() || undefined })
      toast.success(t.started)
      open = false
      void go(w.href(`stories/${story.id}`))
    } catch (err) {
      error = errorMessage(err)
    } finally {
      busy = false
    }
  }
</script>

<Dialog bind:open title={rule ? ruleText(rule).title : t.title} description={rule ? t.fixBody : t.body} hold={text !== initial}>
  <form {id} novalidate onsubmit={submit} class="grid gap-4">
    <Row label={rule ? t.notes : t.instructions} hint={rule ? t.notesHint : t.instructionsHint} error={long ? t.tooLong : undefined}>{#snippet children(x)}<textarea id={x.id} rows="5" class="input" placeholder={rule ? undefined : t.placeholder} aria-describedby={x.describedby} aria-invalid={x.invalid || undefined} bind:value={text}></textarea>{/snippet}</Row>
    {#if error}<Banner title={error} />{/if}
  </form>
  {#snippet footer()}<button class="btn btn-bare" onclick={() => (open = false)}>{m.common.cancel}</button><button class="btn btn-ink" form={id} disabled={busy || long || missing}>{busy ? t.starting : t.start}</button>{/snippet}
</Dialog>
