<script lang="ts">
  import Left from "@lucide/svelte/icons/chevron-left"
  let { href, text }: { href: string; text: string } = $props()
</script>

<a class="btn btn-bare btn-sm mb-4 -ml-2.5 text-muted" {href}><Left />{text}</a>
