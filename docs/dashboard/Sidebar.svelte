<script>
  import { Dialog } from "bits-ui";
  import { Menu, X, Search } from "@lucide/svelte";
  import logo from "../../brand/icon.svg";
  let { pages, current, search } = $props();
  let open = $state(false);
  let width = $state(window.innerWidth);
  $effect(() => {
    if (width >= 1024) open = false;
  });
</script>

<svelte:window bind:innerWidth={width} />
{#snippet brand()}
  <div class="flex items-center gap-2 text-[23px] font-semibold tracking-tight">
    <img src={logo} width="32" alt="" />Ekin
  </div>
{/snippet}
{#snippet links()}
  <nav aria-label="Workspace" class="mt-7">
    {#each pages as { id, label, icon: Icon, group }}
      {#if group}<div class="mt-8 mb-2 px-3 text-xs font-medium text-zinc-500">
          {group}
        </div>{/if}
      <a
        href={"#" + id}
        aria-current={current === id ? "page" : undefined}
        onclick={() => (open = false)}
      >
        <Icon />{label}
      </a>
    {/each}
  </nav>
  <div class="mt-auto pt-8">
    <div class="border-t border-zinc-200 pt-5 px-2 flex gap-3 items-center">
      <span
        class="rounded-full bg-[#e3eaff] text-[#365697] font-semibold size-9 grid place-items-center text-xs"
      >
        HA
      </span>
      <div>
        Hakan
        <p>Workspace owner</p>
      </div>
    </div>
  </div>
{/snippet}
{#if width >= 1024}
  <aside
    class="fixed inset-y-0 left-0 bg-white border-r border-zinc-200 w-58 px-4 py-7 flex flex-col overflow-auto"
  >
    <div class="px-3">{@render brand()}</div>
    <button
      class="flex items-center gap-3 mt-7 bg-zinc-100 text-zinc-600 px-3 py-2.5 rounded-xl"
      onclick={search}
    >
      <Search />Search stories
    </button>
    {@render links()}
  </aside>
{:else}
  <header
    class="bg-white border-b border-zinc-200 flex items-center justify-between px-[4%] py-3"
  >
    <Dialog.Root bind:open>
      <Dialog.Trigger aria-label="Open navigation" class="p-2">
        <Menu />
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay
          class="fixed inset-0 z-10 bg-black/20 backdrop-blur-sm"
        />
        <Dialog.Content
          class="drawer fixed z-20 inset-y-0 left-0 w-68 max-w-[90%] bg-white p-5 flex flex-col overflow-auto"
        >
          <Dialog.Title class="sr-only">Workspace navigation</Dialog.Title>
          <div class="flex justify-between items-center px-2">
            {@render brand()}<Dialog.Close
              aria-label="Close navigation"
              class="p-2"
            >
              <X />
            </Dialog.Close>
          </div>
          {@render links()}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
    {@render brand()}
    <button aria-label="Search stories" class="p-2" onclick={search}>
      <Search />
    </button>
  </header>
{/if}

<style>
  a {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px;
    border-radius: 11px;
    color: #545966;
    margin: 2px 0;
    transition:
      background 0.2s,
      color 0.2s;
  }
  a:hover {
    background: #f6f7fa;
  }
  a[aria-current] {
    background: #edf3ff;
    color: #235ed2;
    font-weight: 600;
  }
  a[aria-current]::after {
    content: "";
    margin-left: auto;
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: currentColor;
  }
  :global(.drawer) {
    transition: translate 0.3s cubic-bezier(0.22, 0.8, 0.2, 1);
  }
  @starting-style {
    :global(.drawer) {
      translate: -100% 0;
    }
  }
</style>
