import type { QueryClientConfig } from '@tanstack/vue-query'

// Nothing goes stale by itself: the backend pushes what changed (REF-2, REF-3),
// so a mounting component or a window focus must not re-fetch.
export const queryClientConfig: QueryClientConfig = {
  defaultOptions: { queries: { staleTime: Infinity } },
}
