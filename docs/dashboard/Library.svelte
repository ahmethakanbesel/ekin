<script>
  import { Heart, X, Image } from "@lucide/svelte";
  import { Dialog } from "bits-ui";
  let { favorites = $bindable() } = $props();
  const assets = [
    "Signal wave",
    "Golden hour",
    "Stacked layers",
    "Afterglow",
    "Data stream",
    "Horizon",
    "Spectrum",
    "In orbit",
    "Light field",
  ].map((title, id) => ({ title, id, uses: [8, 6, 4, 0, 3, 0, 1, 2, 0][id] }));
  let filter = $state("All images");
  let selected = $state(null);
  let results = $derived(
    assets.filter((a) =>
      filter === "Favorites"
        ? favorites.includes(a.id)
        : filter === "Unused"
          ? a.uses === 0
          : true,
    ),
  );
  function toggle(id) {
    favorites = favorites.includes(id)
      ? favorites.filter((i) => i !== id)
      : [...favorites, id];
  }
</script>

<div class="flex gap-2 mb-6 flex-wrap">
  {#each ["All images", "Favorites", "Unused"] as label}
    <button
      class={["btn", { chosen: filter === label }]}
      aria-pressed={filter === label}
      onclick={() => (filter = label)}
    >
      {label}
    </button>
  {/each}
</div>
<div class="grid sm:grid-cols-2 xl:grid-cols-3 gap-5">
  {#each results as asset (asset.id)}
    <div class="panel overflow-hidden relative">
      <button class="story text-left w-full" onclick={() => (selected = asset)}>
        <div class="overflow-hidden">{@render image(asset)}</div>
        <div class="flex items-center gap-3 p-4">
          <Image />{asset.title}
          <p class="ml-auto">
            {asset.uses}
            {asset.uses === 1 ? "use" : "uses"}
          </p>
        </div>
      </button>
      <button
        class="absolute right-3 top-3 bg-white rounded-full p-2 shadow-sm"
        aria-label={"Favorite " + asset.title}
        aria-pressed={favorites.includes(asset.id)}
        onclick={() => toggle(asset.id)}
      >
        <Heart
          fill={favorites.includes(asset.id) ? "#ed4765" : "none"}
          color={favorites.includes(asset.id) ? "#ed4765" : "currentColor"}
        />
      </button>
    </div>
  {:else}<p>Tap a heart to save an image here.</p>{/each}
</div>
{#snippet image(asset)}
  <canvas
    class="w-full aspect-[800/430]"
    {@attach (canvas) => window.paint(canvas, asset.id)}
  ></canvas>
{/snippet}
<Dialog.Root
  open={!!selected}
  onOpenChange={(open) => {
    if (!open) selected = null;
  }}
>
  <Dialog.Portal>
    <Dialog.Overlay class="fixed inset-0 bg-black/30 backdrop-blur-sm" />
    <Dialog.Content
      class="panel float overflow-auto fixed inset-0 m-auto w-[min(92%,800px)] h-fit max-h-[90dvh]"
    >
      {#if selected}
        <div class="flex justify-between items-center p-5">
          <Dialog.Title class="text-lg font-semibold">
            {selected.title}
          </Dialog.Title><Dialog.Close aria-label="Close"><X /></Dialog.Close>
        </div>
        {@render image(selected)}
        <p class="p-5">
          800 × 430 px · {selected.uses}
          {selected.uses === 1 ? "use" : "uses"}
        </p>
      {/if}
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>
