<script lang="ts">
  // Posters for the sample drafts, drawn per subject. `t` (0–1) moves the drawing with playback.
  let { art, t = 0, title, class: cls = "" }: { art: number; t?: number; title?: string; class?: string } = $props();
  const ticks = Array.from({ length: 24 }, (_, i) => i * 15);
  const curve = (x: number) => 720 - 480 * Math.exp(-(((x - 800) / 270) ** 2));
  const hump = Array.from({ length: 81 }, (_, i) => `${i * 20},${curve(i * 20).toFixed(1)}`).join(" L");
  const heart = "M0 34C-52 -4 -40 -46 -14 -46C-4 -46 0 -36 0 -32C0 -36 4 -46 14 -46C40 -46 52 -4 0 34Z";
  const light = $derived(art === 2);
</script>

<div class={["art", cls]} aria-hidden="true">
  <svg viewBox="0 0 1600 900" preserveAspectRatio="xMidYMid slice">
    {#if art === 0}
      <rect width="1600" height="900" fill="#13204a" />
      <g class="subject" style:translate={title ? "15.6% 0" : "0 0"}>
      <circle cx="900" cy="400" r="560" fill="#1a2c63" />
      <circle cx="900" cy="400" r="330" fill="#ffb258" />
      {#each ticks as a}<line x1="900" y1="100" x2="900" y2={a % 90 ? 118 : 138} stroke="#13204a" stroke-width={a % 90 ? 6 : 12} stroke-linecap="round" transform="rotate({a} 900 400)" />{/each}
      {#each [5, 4, 3, 2, 1, 0] as lag}<line x1="900" y1="400" x2="900" y2="160" stroke={lag ? "#e4572e" : "#13204a"} stroke-opacity={lag ? 0.75 - lag * 0.12 : 1} stroke-width="20" stroke-linecap="round" transform="rotate({t * 330 + 52 - lag * (8 + t * 9)} 900 400)" />{/each}
      <line x1="900" y1="400" x2="1040" y2="470" stroke="#13204a" stroke-width="24" stroke-linecap="round" />
      <circle cx="900" cy="400" r="24" fill="#13204a" />
      </g>
    {:else if art === 1}
      <rect width="1600" height="900" fill="#28336f" />
      <circle cx="1130" cy="250" r="130" fill="#ffe9b8" />
      <circle cx="1185" cy="215" r="112" fill="#28336f" />
      <path d="M0 430H260V560H430V690H700V500H860V620H1020V440H1240V560H1370V400H1600V900H0Z" fill="#5a6fc9" />
      <path d="M0 560H180V660H380V780H760V640H900V730H1080V570H1290V680H1430V540H1600V900H0Z" fill="#94a8ef" />
      <path d="M0 720H300V820H820V750H1130V690H1360V790H1600V900H0Z" fill="#dde5ff" />
    {:else if art === 2}
      <rect width="1600" height="900" fill="#eef0f5" />
      <rect x="380" y="190" width="620" height="90" rx="45" fill="#c9ccd8" />
      <rect x="380" y="340" width="840" height="90" rx="45" fill="#e79a93" />
      <rect x="380" y="490" width="840" height="90" rx="45" fill="#3fa877" />
      <rect x="380" y="640" width="520" height="90" rx="45" fill="#3fa877" />
    {:else if art === 3}
      <rect width="1600" height="900" fill="#f7bf45" />
      <circle cx="960" cy={150 + 40 * t} r="110" fill="#fff4d6" />
      <circle cx="800" cy={330 + 20 * t} r="165" fill="#e4572e" />
      <circle cx="800" cy="720" r="275" fill="#3a2608" />
    {:else if art === 4}
      <rect width="1600" height="900" fill="#0d3b8c" />
      {#each [820, 660, 500, 340] as r, i}<circle cx="800" cy="1000" {r} fill={["#1c5bc4", "#3f86e6", "#7db4f5", "#d6ebff"][i]} />{/each}
      {#each [-34, -20, -6, 8, 22, 36] as a}<line x1="800" y1="60" x2="800" y2="330" stroke="#fff2c2" stroke-width="10" stroke-linecap="round" transform="rotate({a} 800 -260)" />{/each}
      <circle cx="800" cy="120" r="74" fill="#ffe08a" />
    {:else if art === 5}
      <rect width="1600" height="900" fill="#3c2470" />
      <g class="subject" style:translate={title ? "15.6% -7%" : "0 0"}>
      <g fill="none" stroke-width="64">
        <circle cx="640" cy="400" r="210" stroke="#8d6be0" />
        <circle cx="980" cy="400" r="210" stroke="#f08bb4" />
        <path d="M640 190a210 210 0 0 1 210 210" stroke="#8d6be0" />
      </g>
      <circle cx={980 + 210 * Math.cos(t * 12.6 - 0.8)} cy={400 + 210 * Math.sin(t * 12.6 - 0.8)} r="46" fill="#fff3da" />
      </g>
    {:else if art === 6}
      <rect width="1600" height="900" fill="#cf4a30" />
      <path d="M0,900 L{hump} L1600,900Z" fill="#f28a68" />
      <path d="M{hump}" fill="none" stroke="#ffe5d2" stroke-width="16" />
      <circle cx="800" cy="240" r="44" fill="#ffe5d2" />
    {:else}
      <rect width="1600" height="900" fill="#0c5a5c" />
      {#each [[500, 440, 3.1, "#f6a58c"], [800, 330, 4.6, "#ff7a62"], [1090, 470, 2.7, "#ffd0bd"]] as [x, y, s, c], i}
        <path d={heart} fill={c as string} transform="translate({x} {y}) scale({(s as number) * (1 + 0.06 * Math.sin(t * 60 + i))})" />
      {/each}
    {/if}
  </svg>
  {#if title}<span class={["title", { light }]}>{title}</span>{/if}
</div>

<style>
  .art {
    position: relative;
    overflow: hidden;
    container-type: size;
  }
  svg {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
  }
  .title {
    position: absolute;
    left: 6cqw;
    bottom: 6cqw;
    max-width: 50cqw;
    color: #fff;
    text-align: left;
    font-family: var(--font-tall);
    font-weight: 800;
    font-size: max(14px, 9cqw);
    line-height: 0.9;
    text-wrap: balance;
  }
  .subject {
    transform-box: view-box;
    transition: translate 0.9s var(--grow);
  }
  @container (aspect-ratio < 1) {
    .title {
      left: 8cqw;
      bottom: 10cqw;
      max-width: 84cqw;
      font-size: 17cqw;
    }
  }
  .title.light {
    color: #2b1c05;
  }
</style>
