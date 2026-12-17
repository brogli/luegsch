import { computed, onScopeDispose, shallowRef, watch } from 'vue'
import { promiseTimeout, useDocumentVisibility } from '@vueuse/core'
import { useQueryClient } from '@tanstack/vue-query'
import {
  getEvents,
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
  const { data, error } = useGetDashboard()
  const streamError = shallowRef<Problem>()

  // REF-2: every event replaces the status. REF-3: the lists are re-fetched only for a new revision.
  const apply = (status: DashboardStatus) => {
    const shown = queryClient.getQueryData<Dashboard>(queryKey)
    if (shown) {
      // Keep the revision of the lists shown, so they count as outdated until their re-fetch succeeds.
      queryClient.setQueryData<Dashboard>(queryKey, {
        ...shown,
        ...status,
        revision: shown.revision,
      })
    }
    if (shown?.revision !== status.revision) void queryClient.invalidateQueries({ queryKey })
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
  let stream: AbortController | undefined
  watch(
    visibility,
    (state) => {
      stream?.abort()
      stream = undefined
      if (state !== 'visible') return
      stream = new AbortController()
      void listen(stream.signal)
    },
    { immediate: true },
  )
  onScopeDispose(() => stream?.abort())

  return { data, error: computed(() => error.value ?? streamError.value) }
}

const isProblem = (e: unknown): e is Problem => typeof e === 'object' && e !== null && 'title' in e
