import { tick } from "svelte";
import { prefersReducedMotion } from "svelte/motion";

const read = () => location.hash.replace(/^#\/?/, "");
const area = (p: string) => p.split("/")[0] ?? "";
export const route = $state({ path: location.hash.startsWith("#/") ? read() : "" });

export function go(path: string) {
  location.hash = `/${path}`;
}

addEventListener("hashchange", () => {
  if (location.hash && !location.hash.startsWith("#/")) return; // a section on the same page
  const next = read();
  const changed = area(next) !== area(route.path);
  const swap = async () => {
    route.path = next;
    await tick();
    if (!changed) return;
    scrollTo({ top: 0, behavior: "instant" });
    document.querySelector<HTMLElement>("[data-page-heading]")?.focus({ preventScroll: true });
  };
  if (!changed || !document.startViewTransition || prefersReducedMotion.current) void swap();
  else document.startViewTransition(swap);
});
