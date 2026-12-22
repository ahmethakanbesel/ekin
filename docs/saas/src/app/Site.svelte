<script lang="ts">
  import Segmented from "../ui/Segmented.svelte";
  import Results from "./Results.svelte";
  import { pieces } from "../data.svelte";
  import { site } from "../store.svelte";
  let { open }: { open: (id: string) => void } = $props();
  const change = $derived(pieces.find((p) => p.id === "titles")!);
  let view = $state<"before" | "after">("before");
  const findings = $derived([
    { text: "Pages share the title “Blog”", where: "6 pages", level: "High", state: change.status === "Ready" ? "Fix approved" : change.status === "In review" ? "Fix in review" : change.status === "Drafting" ? "Fix being drafted" : "Open" },
    { text: "Images have no alt text", where: "14 images", level: "Medium", state: "Open" },
    { text: "Link points to a missing page", where: "/about", level: "Medium", state: "Open" },
    { text: "Page is missing from the sitemap", where: "/pricing", level: "Low", state: "Open" },
  ]);
</script>

<div class="page">
  <h1 class="text-2xl">Site</h1>
  <p class="mt-1 mb-6 text-muted">What the last crawl of {site.host} found. A finding closes only when the next crawl confirms it.</p>
  <div class="overflow-x-auto rounded-2xl border border-line bg-surface">
    <table class="w-full min-w-[520px] text-left">
      <thead class="text-[13px] text-muted"><tr><th class="px-5 py-3 font-medium">Finding</th><th class="font-medium">Where</th><th class="font-medium">Severity</th><th class="pr-5 font-medium">State</th></tr></thead>
      <tbody>
        {#each findings as f}
          <tr class="border-t border-line">
            <td class="px-5 py-3 font-semibold">{f.text}</td>
            <td class="text-muted">{f.where}</td>
            <td class={f.level === "High" ? "font-semibold text-red" : "text-muted"}>{f.level}</td>
            <td class="pr-5">{#if f.state === "Fix in review"}<button class="font-semibold text-blue underline-offset-4 hover:underline" onclick={() => open("titles")}>{f.state}</button>{:else}{f.state}{/if}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
  <div class="mt-9 mb-4 flex flex-wrap items-center justify-between gap-3">
    <h2 class="text-lg">How the title fix reads in search</h2>
    <Segmented bind:value={view} label="Search preview" options={[{ id: "before", label: "Before" }, { id: "after", label: "After" }]} />
  </div>
  <div class="rounded-2xl border border-line bg-surface p-6"><Results fixed={view === "after"} /></div>
</div>
