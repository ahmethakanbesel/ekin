<script lang="ts">
  // The same search results before and after the title fix.
  let { fixed }: { fixed: boolean } = $props();
  const posts = ["What happens while you sleep", "The loop behind every habit", "Good stress, bad stress"];
  const about = ["A tour of one night, stage by stage.", "Cue, routine, reward, and how to change one.", "Why some pressure helps and some does not."];
</script>

<ul class="grid gap-5">
  {#each posts as post, i}
    <li>
      <span class="block text-[13px] text-muted">northwind.example › blog</span>
      <span class="roll text-lg font-semibold text-blue-deep" style:--i={i}>
        <span class={{ off: fixed }} aria-hidden={fixed}>Blog</span>
        <span class={["new", { on: fixed }]} aria-hidden={!fixed}>{post} | Northwind</span>
      </span>
      <span class="roll text-sm text-muted" style:--i={i + 0.5}>
        <span class={{ off: fixed }} aria-hidden={fixed}>No description set.</span>
        <span class={["new", { on: fixed }]} aria-hidden={!fixed}>{about[i]}</span>
      </span>
    </li>
  {/each}
</ul>

<style>
  .roll {
    display: grid;
    overflow: hidden;
    line-height: 1.45;
  }
  .roll > span {
    grid-area: 1/1;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    transition:
      translate 0.6s var(--settle),
      opacity 0.3s;
    transition-delay: calc(var(--i) * 70ms);
  }
  .off {
    translate: 0 -100%;
    opacity: 0;
  }
  .new:not(.on) {
    translate: 0 100%;
    opacity: 0;
  }
</style>
