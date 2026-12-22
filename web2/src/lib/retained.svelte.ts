/**
 * The value, or the last one that was not null, so a dialog about "the item
 * being acted on" keeps its text while it closes.
 */
export function useRetained<T>(value: () => T | null | undefined) {
  let kept = $state.raw<T | null>(null)
  $effect.pre(() => {
    const v = value()
    if (v != null) kept = v
  })
  return { get current(): T | null { return value() ?? kept } }
}
