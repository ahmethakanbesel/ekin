const known = (n: number) => (Number.isFinite(n) && n > 0 ? n : undefined)

/** Where the review's player is, fed by the video's own events. */
export class Player {
  el = $state.raw<HTMLVideoElement>()
  time = $state(0)
  /** Unknown until the video's metadata has loaded. */
  duration = $state<number>()
  paused = $state(true)
  muted = $state(false)
  volume = $state(1)
  rate = $state(1)

  attach = (el: HTMLVideoElement) => {
    this.el = el
    const ctrl = new AbortController()
    const on = (types: string, run: () => void) => {
      for (const t of types.split(" ")) el.addEventListener(t, run, { signal: ctrl.signal })
    }
    // A new source keeps the reviewer's volume and speed. Loading resets the
    // rate, so both are set at the start and again once it has loaded.
    const keep = () => {
      el.muted = this.muted
      el.volume = this.volume
      el.defaultPlaybackRate = el.playbackRate = this.rate
    }
    const timing = () => {
      this.time = el.currentTime
      this.duration = known(el.duration)
    }
    on("loadstart", () => { keep(); this.time = 0; this.duration = undefined; this.paused = true })
    on("loadedmetadata", () => { keep(); timing() })
    on("durationchange timeupdate seeked", timing)
    on("play", () => (this.paused = false))
    on("pause ended", () => (this.paused = true))
    on("volumechange", () => { this.muted = el.muted; this.volume = el.volume })
    on("ratechange", () => (this.rate = el.playbackRate))
    // timeupdate comes about four times a second; the scrubber follows every frame.
    let frame = 0
    const tick = () => { if (!el.paused) this.time = el.currentTime; frame = requestAnimationFrame(tick) }
    on("play", () => { cancelAnimationFrame(frame); tick() })
    on("pause ended", () => cancelAnimationFrame(frame))
    return () => {
      cancelAnimationFrame(frame)
      ctrl.abort()
      if (this.el === el) this.el = undefined
    }
  }
  seek(t: number) {
    if (!this.el || !this.duration) return
    this.el.currentTime = this.time = Math.min(this.duration, Math.max(0, t))
  }
  play() { void this.el?.play().catch(() => undefined) }
  /** Plays from a position (chapters, notes, scenes). */
  playFrom = (t: number) => {
    if (!this.el) return
    this.el.currentTime = t
    this.play()
  }
  toggle = () => (this.el?.paused ? this.play() : this.el?.pause())
  setVolume(v: number) {
    if (!this.el) return
    this.el.volume = this.volume = v
    this.el.muted = this.muted = v === 0
  }
  toggleMute() {
    if (!this.el) return
    if (!this.muted && this.volume > 0) this.el.muted = true
    else {
      this.el.muted = false
      if (this.el.volume === 0) this.el.volume = 1
    }
  }
  setRate(r: number) { if (this.el) this.el.defaultPlaybackRate = this.el.playbackRate = r }
}
