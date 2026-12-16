import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import OpenVue from 'openvue/config'
import type { Dashboard, MergeRequest, RepoStatus } from '@/api/generated/api'
import DashboardPage from '../DashboardPage.vue'

const mr: MergeRequest = {
  repo: 'group/app',
  iid: 7,
  title: 'Fix login',
  webUrl: 'https://gitlab.example/group/app/-/merge_requests/7',
  draft: true,
  author: 'alice',
  reviewers: ['bob', 'carol'],
  approvals: 1,
  unresolvedThreads: 2,
  pipelineStatus: 'failed',
  updatedAt: '2026-12-16T08:00:00Z',
}

const dashboard = (overrides: Partial<Dashboard> = {}): Dashboard => ({
  glabError: null,
  repos: [{ name: 'group/app', lastUpdated: '2026-12-16T08:00:00Z', error: null }],
  lists: [{ name: 'To review', mergeRequests: [mr] }],
  ...overrides,
})

const mountWith = async (body: Dashboard) => {
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => Response.json(body)),
  )
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const wrapper = mount(DashboardPage, {
    global: { plugins: [OpenVue, [VueQueryPlugin, { queryClient }]] },
  })
  await flushPromises()
  return wrapper
}

describe('DashboardPage', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('shows each list with its name, MR count and row fields (MR-1, MR-3, MR-4)', async () => {
    const text = (await mountWith(dashboard())).text()
    for (const s of [
      'To review',
      'Fix login',
      'draft',
      'group/app',
      'alice',
      'bob, carol',
      'failed',
    ]) {
      expect(text).toContain(s)
    }
  })

  it('opens the MR in a new tab on row click (MR-6)', async () => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    await (await mountWith(dashboard())).find('tbody tr').trigger('click')
    expect(open).toHaveBeenCalledWith(mr.webUrl, '_blank', 'noopener')
  })

  it('shows lists as loading until every repo was polled (MR-7)', async () => {
    const repos: RepoStatus[] = [
      { name: 'group/app', lastUpdated: '2026-12-16T08:00:00Z', error: null },
      { name: 'group/lib', lastUpdated: null, error: null },
    ]
    expect((await mountWith(dashboard({ repos }))).find('.p-datatable-loading-icon').exists()).toBe(
      true,
    )
    repos[1] = { name: 'group/lib', lastUpdated: null, error: 'boom' }
    expect((await mountWith(dashboard({ repos }))).find('.p-datatable-loading-icon').exists()).toBe(
      false,
    )
  })

  it('shows when each repo was last updated (MR-8)', async () => {
    const wrapper = await mountWith(dashboard())
    expect(wrapper.find('time[datetime="2026-12-16T08:00:00Z"]').exists()).toBe(true)
  })

  it('prompts to add a repo when none is configured (MR-9)', async () => {
    expect((await mountWith(dashboard({ repos: [] }))).text()).toContain('No repo configured')
  })

  it('shows a banner for a glab error (ERR-1)', async () => {
    const text = (await mountWith(dashboard({ glabError: 'glab not authenticated' }))).text()
    expect(text).toContain('glab not authenticated')
  })

  it('shows a banner naming a failed repo and its error (ERR-2)', async () => {
    const repos = [{ name: 'group/lib', lastUpdated: null, error: '404 Not Found' }]
    expect((await mountWith(dashboard({ repos }))).text()).toContain(
      'Polling group/lib failed: 404 Not Found',
    )
  })
})
