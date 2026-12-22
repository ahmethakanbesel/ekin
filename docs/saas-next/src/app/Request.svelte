<script lang="ts">
  import { Dialog } from "bits-ui";
  import X from "@lucide/svelte/icons/x";
  import Segmented from "../ui/Segmented.svelte";
  import { draft, toast, type Kind } from "../store.svelte";
  let { open = $bindable(false) }: { open: boolean } = $props();
  let kind = $state("Video");
  let idea = $state("");
  const kinds = ["Video", "Short", "Article", "Site fix"].map((k) => ({ id: k, text: k }));
  function send(e: SubmitEvent) {
    e.preventDefault();
    if (!idea.trim()) return;
    draft(idea.trim(), kind as Kind);
    toast("Ekin is on it. The draft will wait for your review");
    idea = "";
    open = false;
  }
</script>

<Dialog.Root bind:open>
  <Dialog.Portal>
    <Dialog.Overlay class="veil" />
    <Dialog.Content class="float fixed top-[16vh] left-1/2 w-[min(520px,calc(100vw-32px))] -translate-x-1/2 rounded-[20px] p-6">
      <div class="mb-1 flex items-center justify-between"><Dialog.Title class="text-xl">New request</Dialog.Title><Dialog.Close class="btn btn-bare btn-icon -mr-2 rounded-full" aria-label="Close"><X /></Dialog.Close></div>
      <Dialog.Description class="mb-5 text-muted">One piece, drafted now, outside any schedule.</Dialog.Description>
      <form onsubmit={send}>
        <Segmented bind:value={kind} items={kinds} name="What to make" />
        <label class="mt-5 mb-1.5 block text-sm font-medium" for="idea">What should it be about?</label>
        <textarea id="idea" class="input resize-none" rows="3" bind:value={idea} placeholder="Why we forget names a second after hearing them"></textarea>
        <div class="mt-5 flex justify-end"><button class="btn btn-corn" disabled={!idea.trim()}>Start the draft</button></div>
      </form>
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>
