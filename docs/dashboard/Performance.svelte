<script>
  import { ArrowUpRight, ArrowDownRight } from "@lucide/svelte";
  let { days } = $props();
  let selected = $state(0);
  let cursor = $state(null);
  const metrics = ["Search clicks", "Video views", "AI citations"];
  const series = [
    31, 34, 29, 42, 44, 38, 51, 47, 39, 42, 56, 52, 49, 61, 64, 58, 69, 72, 61,
    57, 64, 76, 71, 81, 73, 68, 74, 78, 71, 80, 75, 84, 92, 80, 83, 97, 91, 89,
    103, 112, 99, 97, 106, 119, 114, 125, 109, 116, 120, 142, 135, 130, 144,
    151, 139, 145, 165, 156, 174, 187,
  ];
  const data = [
    series.map((n) => n * 8),
    series.map((n, i) => n * 19 + Math.round(440 * Math.sin(i * 1.8))),
    series.map((n, i) => Math.round(n / 13 + 2 * Math.cos(i * 1.3))),
  ];
  let summaries = $derived(
    data.map((values) => {
      const sum = (a) => a.reduce((x, y) => x + y, 0);
      const total = sum(values.slice(-days));
      return {
        total,
        change: Math.round(
          100 * (total / sum(values.slice(-days * 2, -days)) - 1),
        ),
      };
    }),
  );
  let points = $derived(data[selected].slice(-days));
  let max = $derived([1600, 4000, 16][selected]);
  function date(i) {
    return new Date(2026, 5, 30 - days + 1 + i).toLocaleDateString("en-US", {
      month: "short",
      day: "numeric",
    });
  }
  function curve(values) {
    let path = "";
    values.forEach((n, i) => {
      const x = (700 * i) / (days - 1),
        y = 180 - (n / max) * 180,
        mid = x - 350 / (days - 1);
      path +=
        i === 0
          ? "M0 " + y
          : " C" +
            mid +
            " " +
            (180 - (values[i - 1] / max) * 180) +
            " " +
            mid +
            " " +
            y +
            " " +
            x +
            " " +
            y;
    });
    return path;
  }
  let index = $derived(Math.min(cursor ?? 0, days - 1));
</script>

<section aria-label="Performance" class="panel p-4 sm:p-6 flex flex-col">
  <div class="grid grid-cols-3 gap-1">
    {#each summaries as { change, total }, i}
      <button
        aria-pressed={selected === i}
        class="metric text-left"
        onclick={() => (selected = i)}
      >
        <span class="flex items-center gap-2">{metrics[i]}</span>
        <div class="mt-1 flex items-center gap-2 flex-wrap">
          <strong>{total.toLocaleString("en-US")}</strong>
          <small title="Compared with the preceding period">
            {#if change >= 0}<ArrowUpRight />{:else}<ArrowDownRight
              />{/if}{Math.abs(change)}%
          </small>
        </div>
      </button>
    {/each}
  </div>
  <div class="relative mt-9 ml-10 mb-8 flex-1 min-h-40">
    {#each [4, 3, 2, 1, 0] as tick}
      <div class="guide" style:top={100 - tick * 25 + "%"}>
        <span>{((max * tick) / 4).toLocaleString("en-US")}</span>
      </div>
    {/each}
    {#each [0, 1, 2, 3, 4, 5] as tick}
      <span
        class="absolute top-full mt-3 text-xs text-gray-500 whitespace-nowrap date"
        style:left={tick * 20 + "%"}
        style:translate={-tick * 20 + "%"}
      >
        {date(Math.round((tick * (days - 1)) / 5))}
      </span>
    {/each}
    <svg
      class="absolute inset-0 w-full h-full overflow-visible"
      viewBox="0 0 700 180"
      preserveAspectRatio="none"
      aria-hidden="true"
    >
      <defs>
        <linearGradient id="wash" x2="0" y2="1">
          <stop stop-color="#4786ff" stop-opacity=".29" /><stop
            offset="1"
            stop-color="#4786ff"
            stop-opacity=".01"
          />
        </linearGradient>
      </defs>
      <path d={curve(points) + " L700 180 H0 Z"} fill="url(#wash)" />
      <path
        d={curve(points)}
        fill="none"
        stroke="#3979fa"
        stroke-width="2.6"
        vector-effect="non-scaling-stroke"
        stroke-linecap="round"
      />
    </svg>
    <input
      type="range"
      aria-label={metrics[selected]}
      aria-valuetext={date(index) + ", " + points[index]}
      min="0"
      max={days - 1}
      value={index}
      oninput={(e) => (cursor = e.currentTarget.valueAsNumber)}
      onfocus={() => (cursor ??= days - 1)}
      onblur={() => (cursor = null)}
      onpointermove={(e) =>
        (cursor = Math.round(
          (e.offsetX / e.currentTarget.clientWidth) * (days - 1),
        ))}
      onpointerleave={() => (cursor = null)}
    />
    {#if cursor !== null}
      <div
        class="pointer-events-none absolute h-full border-l border-blue-300"
        style:left={(index / (days - 1)) * 100 + "%"}
      >
        <div
          class="absolute size-3 rounded-full bg-blue-500 border-2 border-white shadow -translate-1/2"
          style:top={100 - (points[index] / max) * 100 + "%"}
        ></div>
        <div
          class={[
            "float absolute top-0 bg-zinc-900 text-white rounded-lg px-3 py-2 whitespace-nowrap text-xs",
            index >= days / 2 ? "right-2" : "left-2",
          ]}
        >
          {date(index)} · {points[index].toLocaleString("en-US")}
        </div>
      </div>
    {/if}
  </div>
</section>

<style>
  .metric {
    color: #707581;
    font-size: clamp(11px, 1.1vw, 14px);
  }
  .metric[aria-pressed="true"] span {
    color: #2466ed;
  }
  .metric span:before {
    content: "";
    width: 8px;
    height: 8px;
    background: #d8dce4;
    border-radius: 50%;
    transition: 0.2s;
  }
  .metric[aria-pressed="true"] span:before {
    background: #3979fa;
    box-shadow: 0 0 0 4px #edf4ff;
  }
  strong {
    font-size: clamp(19px, 2.2vw, 32px);
    font-weight: 560;
    letter-spacing: -0.045em;
    color: #16181d;
  }
  small {
    display: flex;
    align-items: center;
    color: #087e53;
    background: #e6f9ef;
    padding: 2px 5px;
    border-radius: 6px;
    font-weight: 550;
    font-size: 12px;
  }
  small :global(svg) {
    width: 14px;
    height: 14px;
  }
  .guide {
    position: absolute;
    width: 100%;
    border-top: 1px dashed #e5e7eb;
  }
  .guide span {
    position: absolute;
    right: calc(100% + 10px);
    translate: 0 -50%;
    color: #777e8c;
    font-size: 12px;
  }
  .relative:has(> input:focus-visible) {
    outline: 2px solid #3979fa;
    outline-offset: 4px;
  }
  input {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    opacity: 0;
    cursor: crosshair;
  }
  path {
    transition: d 0.38s cubic-bezier(0.2, 0.8, 0.2, 1);
  }
  @media (max-width: 639px) {
    .date:not(:first-of-type, :last-of-type, :nth-of-type(3)) {
      display: none;
    }
    .metric span:before {
      display: none;
    }
    .metric div {
      flex-direction: column;
      align-items: start;
      gap: 2px;
    }
  }
</style>
