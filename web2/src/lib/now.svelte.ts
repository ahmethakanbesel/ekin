/** The current time, refreshed every 30 s, for relative labels. */
const clock = $state({ now: Date.now() })
setInterval(() => (clock.now = Date.now()), 30_000)
export const now = () => clock.now
