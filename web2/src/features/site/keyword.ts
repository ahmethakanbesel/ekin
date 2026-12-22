import type { Competitor, CompetitorChange } from "@/api/client"

/** The keyword a competitor's page seems to be after: its title without their name, else the last part of its address. */
export function keywordOf(ch: CompetitorChange, competitor?: Competitor): string {
  let title = ch.title
  const brand = competitor?.name.toLowerCase().split(".")[0]
  if (brand)
    for (const sep of [" | ", " — ", " – ", " - ", " · "]) {
      const parts = title.split(sep)
      if (parts.length > 1 && parts.at(-1)!.toLowerCase().includes(brand)) title = parts.slice(0, -1).join(sep)
    }
  if (title.trim()) return title.trim().toLowerCase().slice(0, 120)
  try {
    const last = new URL(ch.url).pathname.split("/").filter(Boolean).at(-1) ?? ""
    return decodeURIComponent(last).replace(/\.[a-z]+$/, "").replace(/[-_]+/g, " ").trim().slice(0, 120)
  } catch {
    return ""
  }
}
