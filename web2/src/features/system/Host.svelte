<script lang="ts">
  import { untrack } from "svelte"
  import Minus from "@lucide/svelte/icons/minus"
  import Plus from "@lucide/svelte/icons/plus"
  import type { HostProfile } from "@/api/client"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { QUEUE_ORDER, queueFill } from "@/lib/tones"
  import { useSaveProfile } from "@/queries/system"
  import Badge from "@/ui/Badge.svelte"
  import Banner from "@/ui/Banner.svelte"
  import Num from "@/ui/Num.svelte"
  import Row from "@/ui/Row.svelte"
  import Save from "@/ui/Save.svelte"
  import Segmented from "@/ui/Segmented.svelte"
  import Slide from "@/ui/Slide.svelte"
  import Tick from "@/ui/Tick.svelte"
  import Toggle from "@/ui/Toggle.svelte"
  import { hostValues, RENDER_FIELDS, toHost, validateHost } from "./host"
  let { profile: p, current }: { profile: HostProfile; current: boolean } = $props()
  const t = m.system
  const save = useSaveProfile()
  const form = untrack(() => useForm({
    initial: hostValues(p),
    validate: validateHost,
    async submit(v) {
      try {
        await save.mutateAsync(toHost(p, v))
        toast.success(t.saved(p.name))
      } catch {
        // shown in the form
      }
    },
  }))
  const v = form.values
  const limited = $derived(v.cpuLimit > 0 && v.cpuLimit < 100)
  const priorities = $derived([{ id: "0", text: t.priorities.normal }, { id: "10", text: t.priorities.low }, { id: "19", text: t.priorities.lowest }, ...([0, 10, 19].includes(v.nice) ? [] : [{ id: String(v.nice), text: t.niceValue(v.nice) }])])
</script>

<form novalidate onsubmit={form.submit} class="panel @container p-6">
  <h3 class="flex items-center gap-2 text-lg">{p.name}{#if current}<Badge text={t.current} tone="info" />{/if}{#if p.paused}<Badge text={t.paused} tone="attention" />{/if}</h3>
  <div class="mt-5 grid gap-x-12 gap-y-9 @3xl:grid-cols-2">
    <section class="grid content-start gap-5">
      <h4 class="font-semibold">{t.groups.jobs}</h4>
      <Row line label={t.running} hint={v.paused ? t.pausedHint : t.runningHint}>{#snippet children({ id, describedby })}<Toggle {id} {describedby} checked={!v.paused} onchange={(on) => (v.paused = !on)} />{/snippet}</Row>
      <div role="group" aria-label={t.concurrency}>
        <p class="font-medium">{t.concurrency}</p>
        <ul class="mt-2 grid gap-x-8 sm:grid-cols-2 @3xl:grid-cols-1 @5xl:grid-cols-2">
          {#each QUEUE_ORDER as q (q)}
            {const name = $derived(m.system.queues[q]!)}
            <li class="flex items-center gap-2 py-1"><span class={["size-2 rounded-full", queueFill(q)]}></span><span class="flex-1">{name}</span><button type="button" class="btn btn-quiet btn-icon btn-sm" aria-label={t.oneFewer(name)} disabled={v.concurrency[q] <= 0} onclick={() => v.concurrency[q]--}><Minus /></button><span class="num w-6 text-center" aria-live="polite">{v.concurrency[q]}</span><button type="button" class="btn btn-quiet btn-icon btn-sm" aria-label={t.oneMore(name)} disabled={v.concurrency[q] >= 8} onclick={() => v.concurrency[q]++}><Plus /></button></li>
          {/each}
        </ul>
        <p class="mt-1.5 text-sm text-muted">{t.concurrencyHint}</p>
      </div>
      <Row line label={t.heavyExclusive} hint={t.heavyExclusiveHint}>{#snippet children({ id, describedby })}<Toggle {id} {describedby} checked={v.heavyExclusive} onchange={(on) => (v.heavyExclusive = on)} />{/snippet}</Row>
      {#if v.heavyExclusive}
        <div role="group" aria-label={t.heavyQueues}><p class="mb-2 font-medium">{t.heavyQueues}</p><div class="flex flex-wrap gap-x-5 gap-y-2">{#each QUEUE_ORDER as q (q)}<Tick text={m.system.queues[q]!} checked={v.heavyQueues.includes(q)} onchange={(on) => (v.heavyQueues = QUEUE_ORDER.filter((x) => (x === q ? on : v.heavyQueues.includes(x))))} />{/each}</div><p class="mt-1.5 text-sm text-muted">{t.heavyQueuesHint}</p></div>
        <Row label={t.cooldown} hint={t.cooldownHint} error={form.error("cooldownSeconds")}>{#snippet children(x)}<Num {...x} class="max-w-32" min={0} max={3600} value={v.cooldownSeconds} onchange={(s) => (v.cooldownSeconds = s)} onblur={() => form.touch("cooldownSeconds")} />{/snippet}</Row>
      {/if}
    </section>
    <div class="grid content-start gap-9">
      <section class="grid gap-5">
        <h4 class="font-semibold">{t.groups.host}</h4>
        <div><Row line label={t.cpuLimitTitle} hint={t.cpuLimitHint}>{#snippet children({ id, describedby })}<Toggle {id} {describedby} checked={limited} onchange={(on) => (v.cpuLimit = on ? 50 : 0)} />{/snippet}</Row>{#if limited}<div class="mt-2"><Slide label={t.cpuLimitTitle} text={t.cpuLimitValue(v.cpuLimit)} min={10} max={95} step={5} value={v.cpuLimit} onchange={(n) => (v.cpuLimit = Math.round(n))} /></div>{/if}</div>
        <div><p class="mb-2 font-medium">{t.priority}</p><Segmented name={t.priority} value={String(v.nice)} items={priorities} onpick={(n) => (v.nice = Number(n))} /><p class="mt-1.5 text-sm text-muted">{t.priorityHint}</p></div>
      </section>
      <section class="grid gap-5">
        <h4 class="font-semibold">{t.groups.render}</h4>
        <div class="grid items-start gap-5 sm:grid-cols-2">
          {#each RENDER_FIELDS as f (f.name)}<Row label={f.label} hint={f.hint(v[f.name])} error={form.error(f.name)}>{#snippet children(x)}<Num {...x} step={f.step} value={v[f.name]} onchange={(s) => (v[f.name] = s)} onblur={() => form.touch(f.name)} />{/snippet}</Row>{/each}
          <div><p class="mb-2 font-medium">{t.previewFps} <span class="font-normal text-muted">fps</span></p><Segmented name={t.previewFps} value={v.previewFps} items={["15", "24", "30"].map((n) => ({ id: n, text: n }))} onpick={(n) => (v.previewFps = n)} /><p class="mt-1.5 text-sm text-muted">{t.previewFpsHint}</p></div>
          <div><p class="mb-2 font-medium">{t.finalFps} <span class="font-normal text-muted">fps</span></p><Segmented name={t.finalFps} value={v.finalFps} items={["30", "60"].map((n) => ({ id: n, text: n }))} onpick={(n) => (v.finalFps = n)} /><p class="mt-1.5 text-sm text-muted">{t.finalFpsHint}</p></div>
        </div>
      </section>
    </div>
  </div>
  {#if save.error}<div class="mt-5"><Banner title={errorMessage(save.error)} /></div>{/if}
  <div class="mt-6"><Save dirty={form.dirty} saving={form.submitting} /></div>
</form>
