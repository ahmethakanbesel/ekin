<script lang="ts">
  import Diff from "../app/Diff.svelte";
  import Chart from "../ui/Chart.svelte";
  import { pieces } from "../store.svelte";
  const diff = pieces.find((p) => p.id === "titles")!.diff!;
</script>

<section id="site" class="border-y border-line">
  <div class="wrap grid lg:grid-cols-2">
    <div class="min-w-0 py-20 lg:border-r lg:border-line lg:py-28 lg:pr-14">
      <h2 class="headline">Your site gets fixed in your own code.</h2>
      <p class="lede mt-5 mb-10">Ekin reads every page, finds what is broken and opens a pull request once you approve the change.</p>
      <p class="mb-2 font-mono text-[12.5px] text-muted">src/layouts/post.astro</p>
      <Diff lines={diff} />
    </div>
    <div class="min-w-0 py-20 max-lg:border-t max-lg:border-line lg:py-28 lg:pl-14">
      <h2 class="headline">Then you see whether it worked.</h2>
      <p class="lede mt-5 mb-10">Search Console clicks for the page, 28 days before the change and 28 days since. Ekin never claims a win early.</p>
      <Chart height={220} />
      <p class="mt-3 text-[13.5px] text-muted">Sample data. Move along the line to read a day.</p>
    </div>
  </div>
</section>
