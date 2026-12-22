<script lang="ts">
  import type { DeliverableStatus } from "@/api/client"
  import { m } from "@/i18n"
  import { deliverableTone } from "@/lib/tones"
  import { isWorking } from "@/queries/stories"
  import Badge from "@/ui/Badge.svelte"
  let { status, revision }: { status: DeliverableStatus; revision?: number } = $props()
</script>

<Badge text="{revision ? `${m.stories.revisionShort(revision)} · ` : ''}{m.stories.status[status] ?? status}" tone={deliverableTone(status)} busy={isWorking({ status }) && status !== "queued"} struck={status === "rejected"} />
