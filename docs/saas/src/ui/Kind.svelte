<script lang="ts">
  import Play from "@lucide/svelte/icons/play";
  import Smartphone from "@lucide/svelte/icons/smartphone";
  import FileText from "@lucide/svelte/icons/file-text";
  import GitPullRequest from "@lucide/svelte/icons/git-pull-request";
  import { clock, type Piece } from "../data.svelte";
  let { piece }: { piece: Piece } = $props();
  const icons = { Video: Play, Short: Smartphone, Article: FileText, Change: GitPullRequest };
  const Icon = $derived(icons[piece.kind]);
</script>

<span class="inline-flex items-center gap-1.5 whitespace-nowrap [&_svg]:!size-3.5"><Icon />{piece.kind}{#if piece.seconds}<span class="tabular-nums">{clock(piece.seconds)}</span>{/if}</span>
