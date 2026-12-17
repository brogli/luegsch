import { computed, shallowRef, watchEffect } from 'vue'
import { promiseTimeout, useDocumentVisibility } from '@vueuse/core'
import { useQueryClient } from '@tanstack/vue-query'
import {
  getEvents,
  getGetConfigQueryKey,
  getGetDashboardQueryKey,
  useGetDashboard,
  type Dashboard,
  type DashboardStatus,
  type Problem,
} from './generated/api'

const reconnectDelay = 3000

// The dashboard, kept current by the backend's event stream.
export const useDashboard = () => {
  const queryClient = useQueryClient()
  const queryKey = getGetDashboardQueryKey()
  // REF-3: never stale, so only a new revision re-fetches the lists, not a focus of the window.
  const { data, error } = useGetDashboard({ query: { staleTime: Infinity } })
  const streamError = shallowRef<Problem>()

  // REF-2: every event replaces the status. REF-3: the lists are re-fetched only for a new revision.
  let requested: number | undefined // the revision whose lists are on their way
  let configRevision: number | undefined // of the config shown
  const apply = (status: DashboardStatus) => {
    // The config is re-fetched only when it changed, in another tab for one.
    if (configRevision !== undefined && configRevision !== status.configRevision)
      void queryClient.invalidateQueries({ queryKey: getGetConfigQueryKey() })
    configRevision = status.configRevision

    const shown = queryClient.getQueryData<Dashboard>(queryKey)
    if (shown) {
      // Keep the revision of the lists shown, so they count as outdated until their re-fetch succeeds.
      queryClient.setQueryData<Dashboard>(queryKey, {
        ...shown,
        ...status,
        revision: shown.revision,
      })
    }
    if (shown?.revision === status.revision) return
    // The next status often follows at once with the same revision; it must not restart the re-fetch.
    if (status.revision === requested && queryClient.isFetching({ queryKey })) return
    requested = status.revision
    void queryClient.invalidateQueries({ queryKey })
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
