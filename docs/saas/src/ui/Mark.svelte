<script lang="ts">
  let { size = 24 }: { size?: number } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
  <path d="M12 21V11" />
  <path d="M12 14c0-3.3-2.7-6-6-6 0 3.3 2.7 6 6 6Z" fill="currentColor" />
  <path d="M12 11c0-4.4 3.1-7 7-7 0 4.4-3.1 7-7 7Z" fill="currentColor" />
</svg>
