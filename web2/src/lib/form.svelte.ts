export type Errors = Record<string, string | undefined>

/**
 * A form's values, its problems and its submission. A field shows its problem
 * once it has been left, or once the form was submitted; not while first typing.
 */
export function useForm<T extends object>(o: {
  initial: T
  validate?: (values: T) => Errors
  submit: (values: T) => Promise<unknown> | unknown
}) {
  const values = $state<T>($state.snapshot(o.initial) as T)
  let start = $state(JSON.stringify(o.initial))
  let touched = $state<Record<string, boolean>>({})
  let attempted = $state(false)
  let submitting = $state(false)
  const errors = $derived(o.validate?.(values as T) ?? {})
  const dirty = $derived(JSON.stringify(values) !== start)
  const valid = $derived(!Object.values(errors).some(Boolean))
  const form = {
    values: values as T,
    get dirty() { return dirty },
    get valid() { return valid },
    get submitting() { return submitting },
    error: (name: string) => (attempted || touched[name] ? errors[name] : undefined),
    touch: (name: string) => void (touched[name] = true),
    reset(to: T = JSON.parse(start) as T) {
      Object.assign(values, $state.snapshot(to))
      start = JSON.stringify(to)
      touched = {}
      attempted = false
    },
    async submit(e?: Event) {
      e?.preventDefault()
      if (submitting) return
      attempted = true
      if (!valid) {
        // The first field with a problem, once its message is on the page.
        const root = e?.currentTarget as HTMLElement | undefined
        requestAnimationFrame(() => root?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus())
        return
      }
      submitting = true
      try {
        await o.submit($state.snapshot(values) as T)
      } finally {
        submitting = false
      }
    },
  }
  return form
}
export type Form<T extends object> = ReturnType<typeof useForm<T>>
