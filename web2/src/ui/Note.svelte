<script lang="ts">
  import Lock from "@lucide/svelte/icons/lock"
  /** Says why the controls on a page are missing for this role. */
  let { text }: { text: string } = $props()
</script>

<p class="mb-5 flex items-center gap-2 text-sm text-muted"><Lock class="size-3.5!" />{text}</p>
