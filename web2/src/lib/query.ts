// The one place that knows which TanStack Query binding is in use. The query
// modules are the same as in web/; this gives them the hook names they expect.
import {
  createInfiniteQuery,
  createMutation,
  createQuery,
  type CreateMutationOptions,
  type DefaultError,
} from "@tanstack/svelte-query"

export * from "@tanstack/svelte-query"
export { createInfiniteQuery as useInfiniteQuery, createQuery as useQuery }

export function useMutation<TData = unknown, TError = DefaultError, TVariables = void, TContext = unknown>(
  options: CreateMutationOptions<TData, TError, TVariables, TContext>
) {
  return createMutation<TData, TError, TVariables, TContext>(() => options)
}
