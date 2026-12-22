<script lang="ts">
  import { onMount } from "svelte";
  import { prefersReducedMotion } from "svelte/motion";
  /**
   * A standing crop. It is still until something disturbs it: the pointer brushing past,
   * or a gust when `gusts` goes up. It settles on its own and then stops drawing.
   */
  /** `behind` names an element that hides part of the crop, so nothing is drawn under it. */
  let { gusts = 0, behind = "", class: cls = "" }: { gusts?: number; behind?: string; class?: string } = $props();
  let canvas: HTMLCanvasElement;
  let kick: (() => void) | undefined;
  let last = 0;

  $effect(() => {
    if (gusts > last) kick?.();
    last = gusts;
  });

  onMount(() => {
    const ctx = canvas.getContext("2d")!;
    type Blade = { x: number; y: number; h: number; row: number; rest: number; a: number; v: number; tip: boolean };
    let blades: Blade[] = [];
    let rows = 2;
    let w = 0;
    let h = 0;
    let frame = 0;
    let wave = -1;
    let before = 0;
    const dark = matchMedia("(prefers-color-scheme: dark)");
    let shades: string[] = [];
    let tip = "";
    const noise = (n: number) => { const s = Math.sin(n * 127.1) * 43758.5453; return s - Math.floor(s); };

    function paint() {
      const night = getComputedStyle(canvas).colorScheme === "dark" || (getComputedStyle(canvas).colorScheme !== "light" && dark.matches);
      const [from, to] = night ? [[34, 53, 84], [94, 138, 196]] : [[171, 201, 238], [70, 118, 190]];
      shades = Array.from({ length: rows }, (_, r) => `rgb(${from!.map((c, i) => Math.round(c + (to![i]! - c) * (r / (rows - 1)))).join(" ")})`);
      tip = night ? "#eaf2fc" : "#ffffff";
      draw();
    }
    function build() {
      const box = canvas.getBoundingClientRect();
      const dpr = Math.min(2, devicePixelRatio);
      w = box.width;
      h = box.height;
      canvas.width = w * dpr;
      canvas.height = h * dpr;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      const wall = behind ? document.querySelector(behind)?.getBoundingClientRect() : undefined;
      const hole = wall && { l: wall.left - box.left + 14, r: wall.right - box.left - 14, t: wall.top - box.top + 14, b: wall.bottom - box.top };
      blades = [];
      const base: number[] = [];
      for (let y = 34; y < h + 20; y += 11 + 24 * (y / h)) base.push(y);
      rows = base.length;
      let n = 0;
      base.forEach((y, r) => {
        const k = r / (rows - 1);
        const tall = 24 + k * 60;
        const gap = 8 + k * 9;
        for (let x = -gap + (r % 2) * gap * 0.5; x < w + gap; x += gap) {
          n++;
          const len = tall * (0.78 + noise(n + 5) * 0.44);
          if (hole && x > hole.l && x < hole.r && y - len > hole.t && y < hole.b) continue;
          const rest = (noise(n) - 0.5) * 0.3;
          blades.push({ x: x + (noise(n + 9) - 0.5) * gap * 0.7, y, h: len, row: r, rest, a: rest, v: 0, tip: noise(n + 3) > 0.988 });
        }
      });
      paint();
    }
    function draw() {
      ctx.clearRect(0, 0, w, h);
      ctx.lineCap = "round";
      let i = 0;
      while (i < blades.length) {
        const row = blades[i]!.row;
        const stems = [new Path2D(), new Path2D()];
        const ears = [new Path2D(), new Path2D()];
        const s = 0.5 + (row / rows) * 0.7;
        for (; i < blades.length && blades[i]!.row === row; i++) {
          const b = blades[i]!;
          const stem = stems[+b.tip]!;
          const ear = ears[+b.tip]!;
          const tx = b.x + Math.sin(b.a) * b.h;
          const ty = b.y - Math.cos(b.a) * b.h;
          stem.moveTo(b.x, b.y);
          stem.quadraticCurveTo(b.x + Math.sin(b.a * 0.35) * b.h * 0.55, b.y - b.h * 0.55, tx, ty);
          // The ear: one grain at the tip, then pairs down the stem.
          const lean = b.a * 1.5;
          const sin = Math.sin(lean);
          const cos = Math.cos(lean);
          const grain = (x: number, y: number, r: number) => {
            const gx = Math.sin(r) * 2.3 * s;
            const gy = Math.cos(r) * 2.3 * s;
            ear.moveTo(x - gx, y + gy);
            ear.lineTo(x + gx, y - gy);
          };
          grain(tx + sin * 5 * s, ty - cos * 5 * s, lean);
          for (let g = 0; g < 4; g++) {
            const d = g * 4.6 * s;
            for (const side of [-1, 1]) grain(tx - sin * d + cos * side * 2.2 * s, ty + cos * d + sin * side * 2.2 * s, lean + side * 0.4);
          }
        }
        for (const t of [0, 1]) {
          ctx.strokeStyle = t ? tip : shades[row]!;
          ctx.lineWidth = 1.7 * s;
          ctx.stroke(stems[t]!);
          ctx.lineWidth = 3.4 * s;
          ctx.stroke(ears[t]!);
        }
      }
    }
    function step(now: number) {
      const dt = Math.min(0.032, (now - before) / 1000 || 0.016);
      before = now;
      let energy = 0;
      if (wave >= 0) {
        wave += dt * 1100;
        if (wave > w + 300) wave = -1;
      }
      for (const b of blades) {
        let push = 0;
        if (wave >= 0) {
          const d = Math.abs(b.x - wave + b.row * 14);
          if (d < 170) push = (1 - d / 170) * 26;
        }
        b.v += ((b.rest - b.a) * 46 - b.v * 4.6 + push) * dt;
        b.a += b.v * dt;
        energy = Math.max(energy, Math.abs(b.v), Math.abs(b.a - b.rest));
      }
      draw();
      frame = energy > 0.004 || wave >= 0 ? requestAnimationFrame(step) : 0;
    }
    const wake = () => {
      if (frame) return;
      before = performance.now();
      frame = requestAnimationFrame(step);
    };
    let px = 0;
    function brush(e: PointerEvent) {
      const dx = Math.max(-40, Math.min(40, e.clientX - px));
      px = e.clientX;
      if (prefersReducedMotion.current || e.pointerType === "touch" || !dx) return;
      const box = canvas.getBoundingClientRect();
      const x = e.clientX - box.left;
      const y = e.clientY - box.top;
      if (y < -20 || y > h + 20) return;
      for (const b of blades) {
        const d = Math.hypot(b.x - x, (b.y - b.h * 0.6 - y) * 1.1);
        if (d < 95) b.v += (1 - d / 95) * dx * 0.075;
      }
      wake();
    }
    kick = () => {
      if (prefersReducedMotion.current) return;
      wave = 0;
      wake();
    };
    const ro = new ResizeObserver(build);
    ro.observe(canvas);
    const themed = new MutationObserver(paint);
    themed.observe(document.documentElement, { attributeFilter: ["data-theme"] });
    dark.addEventListener("change", paint);
    addEventListener("pointermove", brush, { passive: true });
    const hello = setTimeout(() => kick?.(), 500);
    return () => {
      ro.disconnect();
      themed.disconnect();
      dark.removeEventListener("change", paint);
      removeEventListener("pointermove", brush);
      cancelAnimationFrame(frame);
      clearTimeout(hello);
    };
  });
</script>

<canvas bind:this={canvas} class="pointer-events-none {cls}" aria-hidden="true"></canvas>
