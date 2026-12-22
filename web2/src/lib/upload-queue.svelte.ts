import type { UploadOptions } from "@/api/upload"
import { errorMessage } from "@/lib/errors"

export type UploadItem = {
  key: string
  name: string
  size: number
  state: "waiting" | "uploading" | "failed"
  /** 0–1 of the request body sent. */
  progress: number
  error?: string
}
let nextKey = 0

/**
 * A queue of files uploaded one at a time. Finished uploads leave the queue
 * (the item shows up in its list, still processing); failed ones stay with
 * their error until dismissed. `precheck` refuses a file before it is sent.
 */
export function useUploadQueue({
  upload,
  precheck,
}: {
  upload: (file: File, opts: UploadOptions) => Promise<unknown>
  precheck: (file: File) => string | undefined
}) {
  const items = $state<UploadItem[]>([])
  let queue: Array<{ key: string; file: File }> = []
  let running = false
  let current: { key: string; ctrl: AbortController } | null = null
  const patch = (key: string, p: Partial<UploadItem>) => {
    const it = items.find((x) => x.key === key)
    if (it) Object.assign(it, p)
  }
  const drop = (key: string) => {
    const i = items.findIndex((x) => x.key === key)
    if (i >= 0) items.splice(i, 1)
  }
  async function pump() {
    if (running) return
    running = true
    for (let next = queue.shift(); next; next = queue.shift()) {
      const { key, file } = next
      const ctrl = new AbortController()
      current = { key, ctrl }
      patch(key, { state: "uploading", progress: 0 })
      try {
        await upload(file, { signal: ctrl.signal, onProgress: (progress) => patch(key, { progress }) })
        drop(key)
      } catch (err) {
        if (ctrl.signal.aborted) drop(key)
        else patch(key, { state: "failed", error: errorMessage(err) })
      }
    }
    running = false
    current = null
  }
  return {
    items,
    add(files: Iterable<File>) {
      for (const file of files) {
        const key = `upload-${++nextKey}`
        const error = precheck(file)
        items.push({ key, name: file.name, size: file.size, state: error ? "failed" : "waiting", progress: 0, error })
        if (!error) queue.push({ key, file })
      }
      void pump()
    },
    /** Stops an upload in flight, or takes a waiting one off the queue. */
    cancel(key: string) {
      if (current?.key === key) return current.ctrl.abort()
      queue = queue.filter((q) => q.key !== key)
      drop(key)
    },
    dismiss: drop,
  }
}

/** The lowercase extension of a file name, with its dot ("" for none). */
export function extensionOf(name: string): string {
  const dot = name.lastIndexOf(".")
  return dot >= 0 ? name.slice(dot).toLowerCase() : ""
}
