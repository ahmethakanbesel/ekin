const hasFiles = (e: DragEvent) => !!e.dataTransfer?.types.includes("Files")
/** Files dragged anywhere onto the page. Call during component init. */
export function useFileDrop(enabled: () => boolean, onFiles: (files: FileList) => void) {
  let over = $state(false)
  $effect(() => {
    if (!enabled()) return
    // dragenter and dragleave fire for every child crossed; the count says when the pointer really left.
    let depth = 0
    const ctrl = new AbortController()
    const on = (type: "dragenter" | "dragover" | "dragleave" | "drop", run: (e: DragEvent) => void) =>
      addEventListener(type, (e) => { if (hasFiles(e)) { e.preventDefault(); run(e) } }, { signal: ctrl.signal })
    on("dragenter", () => { depth++; over = true })
    on("dragover", (e) => { e.dataTransfer!.dropEffect = "copy" })
    on("dragleave", () => { depth = Math.max(0, depth - 1); if (!depth) over = false })
    on("drop", (e) => { depth = 0; over = false; if (e.dataTransfer?.files.length) onFiles(e.dataTransfer.files) })
    return () => { over = false; ctrl.abort() }
  })
  return { get over() { return over } }
}
