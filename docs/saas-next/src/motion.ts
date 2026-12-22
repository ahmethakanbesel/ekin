import { prefersReducedMotion } from "svelte/motion";

const css = (name: string) => getComputedStyle(document.documentElement).getPropertyValue(name).trim();
/** A duration, or none when the person asked for less motion. */
export const ms = (n: number) => (prefersReducedMotion.current ? 0 : n);

/** Sends a copy of `from` into `to`: the piece visibly goes to where it will be found next. */
export function flyTo(from: Element | null | undefined, to: Element | null | undefined) {
  if (!from || !to || prefersReducedMotion.current) return;
  const a = from.getBoundingClientRect();
  const b = to.getBoundingClientRect();
  if (!a.width || !b.width) return;
  const ghost = from.cloneNode(true) as HTMLElement;
  ghost.setAttribute("aria-hidden", "true");
  Object.assign(ghost.style, {
    position: "fixed",
    left: `${a.left}px`,
    top: `${a.top}px`,
    width: `${a.width}px`,
    height: `${a.height}px`,
    margin: "0",
    zIndex: "80",
    pointerEvents: "none",
    overflow: "hidden",
    boxShadow: "var(--sh-float)",
  });
  document.body.append(ghost);
  const dx = b.left + b.width / 2 - (a.left + a.width / 2);
  const dy = b.top + b.height / 2 - (a.top + a.height / 2);
  const end = Math.max(0.05, 30 / a.width);
  ghost
    .animate(
      [
        { transform: "none", borderRadius: "14px", opacity: 1, easing: "cubic-bezier(.3,0,.2,1)" },
        { transform: "translate(0,-6px) scale(.94)", borderRadius: "18px", opacity: 1, offset: 0.2, easing: "cubic-bezier(.5,0,.15,1)" },
        { transform: `translate(${dx}px,${dy}px) scale(${end})`, borderRadius: "60px", opacity: 0.9, offset: 0.93 },
        { transform: `translate(${dx}px,${dy}px) scale(${end * 0.6})`, borderRadius: "60px", opacity: 0 },
      ],
      { duration: 680, fill: "forwards" },
    )
    .finished.finally(() => {
      ghost.remove();
      to.animate([{ scale: 1 }, { scale: 1.07 }, { scale: 1 }], { duration: 420, easing: css("--spring") || "ease-out" });
    });
}

/** Animates an element from where it was to where it is now. */
export function settleFrom(el: Element | null | undefined, was: DOMRect) {
  if (!el || prefersReducedMotion.current) return;
  const now = el.getBoundingClientRect();
  el.animate([{ translate: `${was.left - now.left}px ${was.top - now.top}px` }, { translate: "0 0" }], {
    duration: 520,
    easing: css("--spring") || "ease-out",
  });
}

/** Marks an element once it has been scrolled to. */
export const seen = (run: () => void) => (node: HTMLElement) => {
  const io = new IntersectionObserver(
    ([e]) => {
      if (!e?.isIntersecting) return;
      io.disconnect();
      run();
    },
    { threshold: 0.35 },
  );
  io.observe(node);
  return () => io.disconnect();
};
