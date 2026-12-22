import { tick } from "svelte";
import { prefersReducedMotion } from "svelte/motion";

const read = () => location.hash.replace(/^#\/?/, "").split("?")[0] ?? "";
export const route = $state({ path: read() });

/** Moves to a page. Landing, start and app cross over with a view transition. */
export function go(path: string) {
  location.hash = `/${path}`;
}

addEventListener("hashchange", () => {
  if (!/^#\//.test(location.hash) && location.hash !== "") return; // in-page anchor
  const next = read();
  const area = (p: string) => p.split("/")[0];
  const swap = async () => {
    const changed = area(next) !== area(route.path);
    route.path = next;
    await tick();
    if (changed) scrollTo({ top: 0, behavior: "instant" });
  };
  if (area(next) === area(route.path) || !document.startViewTransition || prefersReducedMotion.current) void swap();
  else document.startViewTransition(swap);
});
