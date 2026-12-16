import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import OpenVue from 'openvue/config'
import type { Config, Dashboard, MergeRequest, RepoStatus } from '@/api/generated/api'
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

const config: Config = {
  username: '',
  pollingIntervalSeconds: 60,
  repos: ['group/app'],
  lists: [{ name: 'To review', conditions: [{ fact: 'reviewer', user: 'me', negated: false }] }],
}

const mountWith = async (
  body: Dashboard,
  putResponse: Response = Response.json(config),
  cfg: Config = config,
) => {
  const fetchMock = vi.fn<(url: string, init?: RequestInit) => Promise<Response>>(
    async (url, init) =>
      init?.method === 'PUT' ? putResponse : Response.json(url.includes('config') ? cfg : body),
  )
  vi.stubGlobal('fetch', fetchMock)
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const wrapper = mount(DashboardPage, {
    global: { plugins: [OpenVue, [VueQueryPlugin, { queryClient }]] },
  })
  await flushPromises()
  return Object.assign(wrapper, { fetchMock })
}

const click = (w: Awaited<ReturnType<typeof mountWith>>, label: string) =>
  w
    .findAll('button')
    .find((b) => b.text() === label)!
    .trigger('click')
const putBody = (w: Awaited<ReturnType<typeof mountWith>>) =>
  JSON.parse(
    w.fetchMock.mock.calls.find(([, i]) => i?.method === 'PUT')![1]!.body as string,
  ) as Config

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
      'Failed',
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

  it('writes the conditions out under the list name (MR-14)', async () => {
    expect((await mountWith(dashboard())).text()).toContain('Reviewer is me')
  })

  it('edits a list in place and saves it (MR-15)', async () => {
    const wrapper = await mountWith(dashboard())
    await wrapper.find('[aria-label="Edit list"]').trigger('click')
    await wrapper.find('[aria-label="List name"]').setValue('Mine')
    await click(wrapper, 'Save')
    await flushPromises()
    expect(putBody(wrapper).lists).toEqual([{ ...config.lists[0], name: 'Mine' }])
    expect(wrapper.find('[aria-label="List name"]').exists()).toBe(false)
  })

  it('discards edits on cancel (MR-15)', async () => {
    const wrapper = await mountWith(dashboard())
    await wrapper.find('[aria-label="Edit list"]').trigger('click')
    await wrapper.find('[aria-label="List name"]').setValue('Mine')
    await click(wrapper, 'Cancel')
    expect(wrapper.text()).toContain('To review')
    expect(wrapper.fetchMock.mock.calls.some(([, i]) => i?.method === 'PUT')).toBe(false)
  })

  it('stays in edit mode and shows the problem on 400 (MR-15)', async () => {
    const wrapper = await mountWith(
      dashboard(),
      Response.json(
        { title: 'Bad Request', status: 400, detail: 'list name is empty' },
        { status: 400, headers: { 'Content-Type': 'application/problem+json' } },
      ),
    )
    await wrapper.find('[aria-label="Edit list"]').trigger('click')
    await click(wrapper, 'Save')
    await flushPromises()
    expect(wrapper.text()).toContain('list name is empty')
    expect(wrapper.find('[aria-label="List name"]').exists()).toBe(true)
  })

  it('removes a list in edit mode (MR-16)', async () => {
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    const wrapper = await mountWith(dashboard())
    await wrapper.find('[aria-label="Edit list"]').trigger('click')
    await click(wrapper, 'Remove')
    await flushPromises()
    expect(putBody(wrapper).lists).toEqual([])
  })

  it('adds a new list in edit mode, persisted only on save (MR-16)', async () => {
    const wrapper = await mountWith(dashboard())
    await click(wrapper, 'Add list')
    await wrapper.find('[aria-label="List name"]').setValue('New')
    await click(wrapper, 'Save')
    await flushPromises()
    expect(putBody(wrapper).lists.map((l) => l.name)).toEqual(['To review', 'New'])
  })

  it('drops a new list on cancel (MR-16)', async () => {
    const wrapper = await mountWith(dashboard())
    await click(wrapper, 'Add list')
    await click(wrapper, 'Cancel')
    expect(wrapper.find('[aria-label="List name"]').exists()).toBe(false)
    expect(wrapper.fetchMock.mock.calls.some(([, i]) => i?.method === 'PUT')).toBe(false)
  })

  describe('when dashboard and config list counts differ', () => {
    const two: Config = {
      ...config,
      lists: [config.lists[0]!, { name: 'Second', conditions: [] }],
    }

    it('appends a new list instead of overwriting one (MR-16)', async () => {
      const wrapper = await mountWith(dashboard(), undefined, two)
      await click(wrapper, 'Add list')
      await wrapper.find('[aria-label="List name"]').setValue('New')
      await click(wrapper, 'Save')
      await flushPromises()
      expect(putBody(wrapper).lists.map((l) => l.name)).toEqual(['To review', 'Second', 'New'])
    })

    it('addresses lists by config index and shows loading (MR-15)', async () => {
      const wrapper = await mountWith(dashboard(), undefined, two)
      expect(wrapper.text()).toContain('Second')
      expect(wrapper.findAll('.p-datatable-loading-icon').length).toBe(2)
      await wrapper.findAll('[aria-label="Edit list"]')[1]!.trigger('click')
      await wrapper.find('[aria-label="List name"]').setValue('Renamed')
      await click(wrapper, 'Save')
      await flushPromises()
      expect(putBody(wrapper).lists.map((l) => l.name)).toEqual(['To review', 'Renamed'])
    })
  })
})
