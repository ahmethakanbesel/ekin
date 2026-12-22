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
  <h1 class="t1">Site</h1>
  <p class="mt-1 mb-6 text-muted">What the last crawl of {site.host} found. A finding closes only when the next crawl confirms it.</p>
  <div class="overflow-x-auto rounded-[0_40px_0_0] bg-surface">
    <table class="w-full text-left">
      <thead class="bg-soil text-white"><tr><th class="px-5 py-3 font-bold">Finding</th><th class="hidden font-bold @2xl:table-cell">Where</th><th class="hidden font-bold @2xl:table-cell">Severity</th><th class="pr-5 font-bold">State</th></tr></thead>
      <tbody>
        {#each findings as f}
          <tr class="border-t border-line">
            <td class="px-5 py-3 font-semibold">{f.text}<span class="block text-[15px] font-normal text-muted @2xl:hidden">{f.where}, {f.level.toLowerCase()} severity</span></td>
            <td class="hidden text-muted @2xl:table-cell">{f.where}</td>
            <td class={["hidden @2xl:table-cell", f.level === "High" ? "font-bold text-red" : "text-muted"]}>{f.level}</td>
            <td class="pr-5">{#if f.state === "Fix in review"}<button class="bg-need px-2 py-0.5 font-bold hover:bg-need-deep" onclick={() => open("titles")}>{f.state}</button>{:else}{f.state}{/if}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
  <div class="mt-9 mb-4 flex flex-wrap items-center justify-between gap-3">
    <h2 class="t2">How the title fix reads in search</h2>
    <Segmented bind:value={view} label="Search preview" options={[{ id: "before", label: "Before" }, { id: "after", label: "After" }]} />
  </div>
  <div class="rounded-[0_40px_0_0] bg-surface p-6"><Results fixed={view === "after"} /></div>
</div>
