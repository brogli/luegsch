import { computed, shallowRef, watchEffect } from 'vue'
import { promiseTimeout, useDocumentVisibility } from '@vueuse/core'
import { useQueryClient, type QueryKey } from '@tanstack/vue-query'
import {
  getEvents,
  getGetConfigQueryKey,
  getGetDashboardQueryKey,
  useGetDashboard,
  type Config,
  type Dashboard,
  type DashboardStatus,
  type Problem,
} from './generated/api'

const reconnectDelay = 3000

// The dashboard, kept current by the backend's event stream.
export const useDashboard = () => {
  const queryClient = useQueryClient()
  const queryKey = getGetDashboardQueryKey()
  const configKey = getGetConfigQueryKey()
  const { data, error } = useGetDashboard()
  const streamError = shallowRef<Problem>()

  // Re-fetches a query for a revision it does not show yet. The next status often follows at once
  // with the same revision; it must not restart the re-fetch.
  const refetcher = (queryKey: QueryKey) => {
    let requested: number | undefined
    return (revision: number) => {
      if (revision === requested && queryClient.isFetching({ queryKey })) return
      requested = revision
      void queryClient.invalidateQueries({ queryKey })
    }
  }
  const refetchLists = refetcher(queryKey)
  const refetchConfig = refetcher(configKey)

  // REF-2: every event replaces the status. REF-3: lists and config are re-fetched only for a new revision.
  const apply = (status: DashboardStatus) => {
    const config = queryClient.getQueryData<Config>(configKey)
    if (config?.revision !== status.configRevision) refetchConfig(status.configRevision)

    const shown = queryClient.getQueryData<Dashboard>(queryKey)
    if (shown) {
      // Keep the revision of the lists shown, so they count as outdated until their re-fetch succeeds.
      queryClient.setQueryData<Dashboard>(queryKey, {
        ...shown,
        ...status,
        revision: shown.revision,
      })
    }
    if (shown?.revision !== status.revision) refetchLists(status.revision)
  }

  const listen = async (signal: AbortSignal) => {
    while (!signal.aborted) {
      try {
        // Reconnecting here, not in the generated client, so a failure can be shown.
        const events = await getEvents({ signal, reconnect: false })
        streamError.value = undefined
        for await (const status of events) apply(status)
      } catch (e) {
        if (!signal.aborted && isProblem(e)) streamError.value = e
      }
      await promiseTimeout(reconnectDelay)
    }
  }

  // REF-4: a hidden dashboard holds no connection.
  const visibility = useDocumentVisibility()
  watchEffect((onCleanup) => {
    if (visibility.value !== 'visible') return
    const stream = new AbortController()
    onCleanup(() => stream.abort())
    void listen(stream.signal)
  })

  return { data, error: computed(() => error.value ?? streamError.value) }
}

const isProblem = (e: unknown): e is Problem => typeof e === 'object' && e !== null && 'title' in e
