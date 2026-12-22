<script lang="ts">
  import Globe from "@lucide/svelte/icons/globe";
  import ArrowRight from "@lucide/svelte/icons/arrow-right";
  import { go } from "../router.svelte";
  import { site } from "../store.svelte";

  let { id, named = false, onblue = false }: { id: string; named?: boolean; onblue?: boolean } = $props();
  let text = $state("");
  let error = $state("");
  let input: HTMLInputElement;

  function submit(e: SubmitEvent) {
    e.preventDefault();
    let host = "";
    try {
      host = new URL(/^https?:\/\//i.test(text.trim()) ? text.trim() : `https://${text.trim()}`).hostname.replace(/^www\./, "");
    } catch {
      // handled below: an unreadable address and one without a dot get the same message
    }
    if (!/^[^\s.]+(\.[^\s.]+)+$/.test(host)) {
      error = text.trim() ? "That is not a website address. Try something like yourcompany.com." : "Enter your website address first.";
      input.focus();
      return;
    }
    site.host = host;
    go("start");
  }
</script>

<form onsubmit={submit} novalidate class="w-full max-w-[480px]" style:view-transition-name={named ? "site" : undefined}>
  <div class={["box", { bad: error }]}>
    <Globe class="ml-3 text-muted" />
    <label class="sr-only" for={id}>Your website</label>
    <input
      {id}
      bind:this={input}
      bind:value={text}
      oninput={() => (error = "")}
      type="text"
      inputmode="url"
      autocomplete="url"
      autocapitalize="none"
      spellcheck="false"
      placeholder="yourcompany.com"
      aria-invalid={!!error}
      aria-describedby={error ? `${id}-error` : undefined}
    />
    <button class="btn btn-primary go !h-11 !px-4 !text-[15px]">Start with my site<ArrowRight class="arrow" /></button>
  </div>
  {#if error}<p id="{id}-error" role="alert" class={["mt-2.5 text-left text-sm font-medium", onblue ? "text-white" : "text-red"]}>{error}</p>{/if}
</form>

<style>
  .box {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 5px;
    background: #fff;
    border: 1px solid #cfcfda;
    border-radius: 15px;
    box-shadow: 0 1px 2px rgb(26 26 60 / 0.06), 0 8px 24px rgb(26 26 60 / 0.06);
    transition:
      border-color 0.2s,
      box-shadow 0.25s;
  }
  .box:focus-within {
    border-color: var(--color-blue);
    box-shadow: 0 0 0 4px rgb(47 91 234 / 0.16);
  }
  .bad {
    border-color: var(--color-red);
    animation: nudge 0.36s var(--out);
  }
  input {
    flex: 1;
    min-width: 0;
    height: 44px;
    padding-inline: 6px;
    background: none;
    color: var(--color-ink);
    font-size: 16px;
    outline: none;
  }
  input::placeholder {
    color: #6b6b78;
  }
  .go :global(.arrow) {
    transition: translate 0.4s var(--spring);
  }
  .go:hover :global(.arrow) {
    translate: 3px 0;
  }
  @keyframes nudge {
    25% {
      translate: -5px 0;
    }
    60% {
      translate: 4px 0;
    }
  }
  @media (max-width: 440px) {
    .go :global(.arrow) {
      display: none;
    }
  }
</style>
