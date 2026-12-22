/** A change revision's change.json. */
export type ChangeManifest = {
  base: { source: string; repo?: string; branch?: string; sha?: string; dir?: string }
  files: { path: string; status: "added" | "modified" | "deleted"; additions: number; deletions: number; binary?: boolean }[]
  build?: { ok: boolean; exitCode: number; seconds: number; output: string; at: string }
}
export type DiffLine = { kind: "add" | "del" | "ctx" | "hunk" | "meta"; text: string; old?: number; new?: number }
export type DiffFile = { path: string; lines: DiffLine[]; binary: boolean }

/** Splits a unified git patch into files and numbered lines. */
export function parsePatch(patch: string): DiffFile[] {
  const files: DiffFile[] = []
  let file: DiffFile | undefined
  let oldN = 0
  let newN = 0
  for (const raw of patch.split("\n")) {
    if (raw.startsWith("diff --git ")) {
      file = { path: /^diff --git a\/(.*) b\/(.*)$/.exec(raw)?.[2] ?? raw.slice(11), lines: [], binary: false }
      files.push(file)
      continue
    }
    if (!file) continue
    if (raw.startsWith("@@")) {
      const h = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@/.exec(raw)
      oldN = Number(h?.[1] ?? 0)
      newN = Number(h?.[2] ?? 0)
      file.lines.push({ kind: "hunk", text: raw })
    } else if (raw.startsWith("GIT binary patch") || raw.startsWith("Binary files")) file.binary = true
    else if (file.binary || /^(index |--- |\+\+\+ )/.test(raw)) continue
    else if (/^(new|deleted) file mode|^old mode|^new mode|^similarity|^rename|^\\/.test(raw)) file.lines.push({ kind: "meta", text: raw })
    else if (raw.startsWith("+")) file.lines.push({ kind: "add", text: raw.slice(1), new: newN++ })
    else if (raw.startsWith("-")) file.lines.push({ kind: "del", text: raw.slice(1), old: oldN++ })
    else if (raw.startsWith(" ")) file.lines.push({ kind: "ctx", text: raw.slice(1), old: oldN++, new: newN++ })
  }
  return files
}
