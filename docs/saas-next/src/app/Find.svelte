<script lang="ts">
  import { Command, Dialog } from "bits-ui";
  import Search from "@lucide/svelte/icons/search";
  import Plus from "@lucide/svelte/icons/plus";
  import ArrowRight from "@lucide/svelte/icons/arrow-right";
  import Cover from "../ui/Cover.svelte";
  import { pieces, label } from "../store.svelte";
  let { open = $bindable(false), onview, show, request }: { open: boolean; onview: (v: string) => void; show: (id: string) => void; request: () => void } = $props();
  const views = [["review", "Review"], ["calendar", "Calendar"], ["pipelines", "Pipelines"], ["site", "Site"], ["answers", "AI answers"]] as const;
  function run(f: () => void) {
    open = false;
    f();
  }
</script>

<Dialog.Root bind:open>
  <Dialog.Portal>
    <Dialog.Overlay class="veil" />
    <Dialog.Content class="float fixed top-[14vh] left-1/2 w-[min(560px,calc(100vw-32px))] -translate-x-1/2 overflow-hidden rounded-[18px]">
      <Dialog.Title class="sr-only">Find</Dialog.Title>
      <Command.Root>
        <div class="flex items-center gap-3 border-b border-line px-4"><Search class="text-muted" /><Command.Input class="h-13 flex-1 bg-transparent text-base outline-none placeholder:text-muted" placeholder="Find a piece or a page" /></div>
        <Command.List class="scroll max-h-[360px] p-1.5">
          <Command.Viewport>
            <Command.Empty class="px-3 py-8 text-center text-muted">Nothing matches that.</Command.Empty>
            <Command.Item class="menu-item" value="new request" onSelect={() => run(request)}><Plus class="mx-2" />New request</Command.Item>
            {#each pieces as p (p.id)}<Command.Item class="menu-item" value="{p.title} {p.kind} {p.id}" onSelect={() => run(() => show(p.id))}><Cover art={p.art} class="h-6 w-8 rounded-[5px]" /><span class="truncate">{p.title}</span><span class="num ml-auto pl-3 text-[13px] text-muted">{label(p)}</span></Command.Item>{/each}
            {#each views as [id, text]}<Command.Item class="menu-item" value="go to {text}" onSelect={() => run(() => onview(id))}><ArrowRight class="mx-2" />Go to {text}</Command.Item>{/each}
          </Command.Viewport>
        </Command.List>
      </Command.Root>
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>
