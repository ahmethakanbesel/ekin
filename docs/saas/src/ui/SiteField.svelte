<script lang="ts">
  import { go } from "../router.svelte";
  import { site } from "../store.svelte";

  let { id }: { id: string } = $props();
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

<form onsubmit={submit} novalidate class="w-full max-w-[540px]">
  <div class={["box", { bad: error }]}>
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
    <button class="btn btn-need !h-auto !px-5 !text-lg">Start with my site</button>
  </div>
  {#if error}<p id="{id}-error" role="alert" class="mt-2.5 font-semibold text-need">{error}</p>{/if}
</form>

<style>
  .box {
    display: flex;
    height: 60px;
    background: #fff;
    border-radius: 0 14px 0 0;
  }
  .box:focus-within {
    outline: 3px solid var(--color-need);
    outline-offset: 3px;
  }
  .bad {
    background: var(--color-red-soft);
  }
  input {
    flex: 1;
    min-width: 0;
    padding-inline: 16px;
    background: none;
    color: var(--color-ink);
    font-size: 19px;
    outline: none;
  }
  input::placeholder {
    color: #587064;
  }
  @media (max-width: 440px) {
    .box :global(.btn) {
      padding-inline: 12px !important;
      font-size: 16px !important;
    }
    input {
      padding-inline: 12px 4px;
      font-size: 17px;
    }
  }
</style>
