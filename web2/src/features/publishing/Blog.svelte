<script lang="ts">
  import { untrack } from "svelte"
  import Trash from "@lucide/svelte/icons/trash-2"
  import type { BlogTarget, ImageDetection } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { useDeleteBlog, useDetectBlogImage, useSaveBlog } from "@/queries/integrations"
  import Banner from "@/ui/Banner.svelte"
  import Choice from "@/ui/Choice.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Row from "@/ui/Row.svelte"
  import Save from "@/ui/Save.svelte"
  import Text from "@/ui/Text.svelte"
  import Toggle from "@/ui/Toggle.svelte"
  import { blogValues, DEFAULT_LOCALE, DEFAULT_PATH, exampleUrl, KINDS, MODES, toBlogInput, validateBlog } from "./blog"
  let { blog }: { blog: BlogTarget | undefined } = $props()
  const w = useWorkspace()
  const t = m.blog
  const i = m.blog.image
  const [save, del, detect] = untrack(() => [useSaveBlog(w.id), useDeleteBlog(w.id), useDetectBlogImage(w.id)] as const)
  const hasToken = $derived(blog?.hasToken ?? false)
  let removing = $state(false)
  let found = $state.raw<ImageDetection>()
  const form = untrack(() => useForm({
    initial: blogValues(blog),
    validate: (v) => validateBlog(v, hasToken),
    async submit(v) {
      try {
        await save.mutateAsync(toBlogInput(v))
        toast.success(t.saved)
        form.reset({ ...v, token: "" })
      } catch {
        // shown in the form
      }
    },
  }))
  const v = form.values
  const other = $derived((v.defaultLocale.trim() || DEFAULT_LOCALE) === "en" ? "tr" : "en")
  async function look() {
    try {
      found = await detect.mutateAsync()
      const img = found.image
      if (!found.supported || !img) return
      Object.assign(v, { imageOn: true, imageField: img.field, imageAltField: img.altField ?? "", imageCreditField: img.creditField ?? "", imageFile: img.file, imageValue: img.value })
    } catch {
      // shown in the form
    }
  }
  async function remove() {
    try {
      await del.mutateAsync()
      toast.success(t.removed)
    } catch {
      return false // shown in the dialog
    }
  }
</script>

<Panel title={t.title} description={t.description}>
  {#snippet aside()}{#if blog && w.canManage}<button class="btn btn-bare btn-sm -ml-2.5 text-red" onclick={() => (removing = true)}><Trash />{t.remove}</button>{/if}{/snippet}
  {#if !blog && !w.canManage}<p class="text-muted">{t.notSetReadOnly}</p>
  {:else}
    <form novalidate onsubmit={form.submit}>
      <fieldset disabled={!w.canManage} class="grid gap-5">
        {#if !blog}<p class="text-muted">{t.notSet}</p>{/if}
        <Row label={t.kind}><Choice cards name={t.kind} value={v.kind} options={KINDS.map((k) => ({ value: k, text: t.kinds[k], hint: t.kindHints[k] }))} onpick={(k) => (v.kind = k)} /></Row>
        {#if v.kind === "github"}
          <div class="grid gap-5 sm:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]"><Text {form} name="repo" label={t.repo} hint={t.repoHint} placeholder={t.repoPlaceholder} spellcheck="false" autocomplete="off" /><Text {form} name="branch" label={t.branch} hint={t.branchHint} placeholder="main" spellcheck="false" autocomplete="off" /></div>
          <Row label={t.mode}><Choice cards name={t.mode} value={v.mode} options={MODES.map((k) => ({ value: k, text: t.modes[k], hint: t.modeHints[k] }))} onpick={(k) => (v.mode = k)} /></Row>
          <Text {form} name="token" type="password" autocomplete="new-password" label={t.token} placeholder={hasToken ? t.tokenStoredPlaceholder : "github_pat_…"} hint={hasToken ? t.tokenStored : v.mode === "pull_request" ? t.tokenHintPullRequests : t.tokenHint} />
        {:else}<Text {form} name="dir" label={t.dir} hint={t.dirHint} placeholder={t.dirPlaceholder} spellcheck="false" autocomplete="off" />{/if}
        <div class="grid items-start gap-5 sm:grid-cols-2">
          <Text {form} name="contentDir" label={t.contentDir} hint={t.contentDirHint} placeholder={t.contentDirPlaceholder} spellcheck="false" autocomplete="off" />
          <Text {form} name="publicDir" label={t.publicDir} hint={t.publicDirHint} placeholder={t.publicDirPlaceholder} spellcheck="false" autocomplete="off" />
          <Text {form} name="siteUrl" type="url" label={t.siteUrl} hint={t.siteUrlHint} placeholder={t.siteUrlPlaceholder} spellcheck="false" autocomplete="off" />
          <Text {form} name="defaultLocale" label={t.defaultLocale} hint={t.defaultLocaleHint} placeholder={DEFAULT_LOCALE} spellcheck="false" autocomplete="off" />
        </div>
        <div><Text {form} name="pathTemplate" label={t.pathTemplate} hint={t.pathTemplateHint} placeholder={DEFAULT_PATH} spellcheck="false" autocomplete="off" /><p class="mt-1.5 text-sm break-words">{t.examples(exampleUrl(v.siteUrl, v.pathTemplate, ""), exampleUrl(v.siteUrl, v.pathTemplate, `${other}/`))}</p></div>
        <Text {form} name="author" label={t.author} hint={t.authorHint} />
        <Row line label={t.draft} hint={t.draftHint}>{#snippet children({ id, describedby })}<Toggle {id} {describedby} disabled={!w.canManage} checked={v.draft} onchange={(on) => (v.draft = on)} />{/snippet}</Row>
        <div class="border-t border-line pt-6"><h3>{i.title}</h3><p class="mt-0.5 text-sm text-muted">{i.description}</p></div>
        <Row line label={i.enable} hint={i.enableHint}>{#snippet children({ id, describedby })}<Toggle {id} {describedby} disabled={!w.canManage} checked={v.imageOn} onchange={(on) => (v.imageOn = on)} />{/snippet}</Row>
        {#if v.imageOn}
          <Text {form} name="imageField" label={i.field} hint={i.fieldHint} placeholder={i.fieldPlaceholder} spellcheck="false" autocomplete="off" />
          <div class="grid items-start gap-5 sm:grid-cols-2">
            <Text {form} name="imageAltField" label={i.altField} hint={i.altFieldHint} spellcheck="false" autocomplete="off" />
            <Text {form} name="imageCreditField" label={i.creditField} hint={i.creditFieldHint} spellcheck="false" autocomplete="off" />
            <Text {form} name="imageFile" label={i.file} hint={i.fileHint} placeholder={i.filePlaceholder} spellcheck="false" autocomplete="off" />
            <Text {form} name="imageValue" label={i.value} hint={i.valueHint} placeholder={i.valuePlaceholder} spellcheck="false" autocomplete="off" />
          </div>
        {/if}
        {#if w.canManage}
          <div class="flex flex-wrap items-center gap-3"><button type="button" class="btn btn-quiet" disabled={!blog || detect.isPending} onclick={look}>{detect.isPending ? i.detecting : i.detect}</button><p class="flex-1 basis-52 text-sm text-muted">{blog ? i.detectHint : i.detectNeedsSave}</p></div>
          {#if detect.error}<Banner title={errorMessage(detect.error)} />{/if}
          {#if found}<div role="status"><Banner tone={found.supported ? "ok" : "warning"} title={found.supported ? i.detected : i.notDetected}><p>{found.reason}</p>{#each found.warnings as x (x)}<p>{x}</p>{/each}{#if found.posts.length}<p class="text-muted">{i.postsRead(found.posts.length)} {found.posts.join(", ")}</p>{/if}</Banner></div>{/if}
        {/if}
        {#if save.error}<Banner title={errorMessage(save.error)} />{/if}
        {#if w.canManage}<Save dirty={form.dirty} always={!blog} saving={form.submitting} text={t.save} />{/if}
      </fieldset>
    </form>
  {/if}
</Panel>
<Confirm bind:open={removing} title={t.removeTitle} body={t.removeBody} action={t.remove} run={remove} onclose={() => del.reset()}>{#if del.error}<Banner title={errorMessage(del.error)} />{/if}</Confirm>
