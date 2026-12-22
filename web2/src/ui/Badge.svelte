<script lang="ts">
  import { badgeTone, type Tone } from "@/lib/tones"
  let { text, tone = "neutral", busy = false, title, struck = false }: { text: string; tone?: Tone; busy?: boolean; title?: string; struck?: boolean } = $props()
</script>

<span class={["badge", badgeTone[tone], struck && "line-through decoration-1"]} {title}>{#if busy}<span class="spinner size-2.5! border-[1.5px]!"></span>{/if}{text}</span>
