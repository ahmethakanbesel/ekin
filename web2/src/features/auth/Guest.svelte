<script lang="ts">
  import type { Snippet } from "svelte"
  import { m } from "@/i18n"
  import Mark from "@/ui/Mark.svelte"
  let { children }: { children: Snippet } = $props()
</script>

<main class="grid min-h-dvh content-center justify-items-center px-5 py-12">
  <div class="mb-7 flex items-center gap-2.5 text-xl font-semibold"><Mark size={34} />{m.app.name}</div>
  <div class="w-full max-w-[25rem]">{@render children()}</div>
</main>
