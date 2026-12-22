<script lang="ts">
  import type { Snippet } from "svelte"
  import { m } from "@/i18n"
  import UserMenu from "@/features/auth/UserMenu.svelte"
  import Mark from "./Mark.svelte"
  /** A page outside any workspace. */
  let { children }: { children: Snippet } = $props()
</script>

<div class="mx-auto w-[min(56rem,100%-2.5rem)] pb-20">
  <header class="flex items-center justify-between py-6"><a href="/" class="flex items-center gap-2.5 rounded-lg text-lg font-semibold"><Mark size={30} />{m.app.name}</a><UserMenu /></header>
  <main class="pt-8">{@render children()}</main>
</div>
