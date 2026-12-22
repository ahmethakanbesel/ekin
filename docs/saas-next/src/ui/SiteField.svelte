<script lang="ts">
  import Globe from "@lucide/svelte/icons/globe";
  import { ui } from "../store.svelte";
  import { go } from "../router.svelte";
  let { id, travels = false }: { id: string; travels?: boolean } = $props();
  let bad = $state(false);
  let form: HTMLFormElement;
  function start(e: SubmitEvent) {
    e.preventDefault();
    const site = ui.site.trim().replace(/^https?:\/\//, "").replace(/\/.*$/, "");
    bad = !/^[^\s.]+(\.[^\s.]+)+$/.test(site);
    if (bad) return void form.querySelector("input")?.focus();
    ui.site = site;
    go("start");
  }
</script>

<form bind:this={form} class="w-full max-w-[440px]" onsubmit={start} novalidate>
  <div class={["site flex items-center gap-2 rounded-[17px] bg-white p-[5px] pl-4 text-navy", { bad }]} style={travels ? "view-transition-name:site" : ""}>
    <Globe class="text-[#51648a]" />
    <label class="sr-only" for={id}>Your website</label>
    <input {id} bind:value={ui.site} oninput={() => (bad = false)} class="h-11 min-w-0 flex-1 bg-transparent text-base outline-none placeholder:text-[#51648a]" placeholder="yourcompany.com" inputmode="url" autocomplete="url" autocapitalize="off" spellcheck="false" aria-invalid={bad} aria-describedby="{id}-err" />
    <button class="btn btn-corn btn-lg h-11 px-4.5 max-sm:px-3">Start with my site</button>
  </div>
  <p id="{id}-err" class="mt-2 h-5 pl-4 text-sm" role="alert">{bad ? "Enter a web address, like yourcompany.com" : ""}</p>
</form>

<style>
  .site {
    box-shadow:
      0 0 0 1px rgb(10 25 54 / 0.1),
      0 6px 20px rgb(10 25 54 / 0.1);
    transition: box-shadow 0.2s;
  }
  .site:focus-within {
    box-shadow:
      0 0 0 2px #345ca8,
      0 6px 20px rgb(10 25 54 / 0.14);
  }
  @media (prefers-reduced-motion: no-preference) {
    .bad {
      animation: no 0.36s ease-out;
    }
  }
  @keyframes no {
    20%,
    60% {
      translate: -5px 0;
    }
    40%,
    80% {
      translate: 5px 0;
    }
  }
</style>
