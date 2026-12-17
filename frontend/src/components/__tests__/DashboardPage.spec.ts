import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import OpenVue from 'openvue/config'
import type {
  Config,
  Dashboard,
  DashboardStatus,
  MergeRequest,
  RepoStatus,
} from '@/api/generated/api'
import { queryClientConfig } from '@/api/queryClient'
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
  revision: 1,
  configRevision: 1,
  version: '1.2.3-abc',
  glabError: null,
  discoveryError: null,
  status: null,
  repos: [
    { name: 'group/app', source: 'manual', lastUpdated: '2026-12-16T08:00:00Z', error: null },
  ],
  lists: [{ name: 'To review', mergeRequests: [mr] }],
  ...overrides,
})

const config: Config = {
  revision: 1,
  username: '',
  pollingIntervalSeconds: 60,
  repos: ['group/app'],
  lists: [
    {
      name: 'To review',
      groups: [{ conditions: [{ fact: 'reviewer', user: 'me', negated: false }] }],
    },
  ],
}

// A fake event stream; the test pushes statuses into it.
const eventStream = () => {
  let controller!: ReadableStreamDefaultController<Uint8Array>
  const body = new ReadableStream<Uint8Array>({ start: (c) => void (controller = c) })
  return {
    response: new Response(body, { headers: { 'Content-Type': 'text/event-stream' } }),
    push: (status: DashboardStatus) =>
      controller.enqueue(new TextEncoder().encode(`data: ${JSON.stringify(status)}\n\n`)),
  }
}

// body is the dashboard, or a function that answers each fetch of it.
const mountWith = async (
  body: Dashboard | (() => Promise<Response>),
  putResponse: Response = Response.json(config),
  cfg: Config = config,
) => {
  // One entry per connection to the event stream, newest last.
  const streams: (ReturnType<typeof eventStream> & { signal: AbortSignal })[] = []
  const fetchMock = vi.fn<(url: string, init?: RequestInit) => Promise<Response>>(
    async (url, init) => {
      if (url.includes('events')) {
        const stream = { ...eventStream(), signal: init!.signal! }
        streams.push(stream)
        return stream.response
      }
      if (init?.method === 'PUT') return putResponse
      if (url.includes('config')) return Response.json(cfg)
      return typeof body === 'function' ? body() : Response.json(body)
    },
  )
  vi.stubGlobal('fetch', fetchMock)
  const queryClient = new QueryClient(queryClientConfig)
  const wrapper = mount(DashboardPage, {
    attachTo: document.body,
    global: { plugins: [OpenVue, [VueQueryPlugin, { queryClient }]] },
  })
  await flushPromises()
  const dashboardFetches = () => fetchMock.mock.calls.filter(([url]) => url.includes('dashboard'))
  return Object.assign(wrapper, { fetchMock, streams, dashboardFetches })
}

const setVisibility = (state: DocumentVisibilityState) => {
  vi.spyOn(document, 'visibilityState', 'get').mockReturnValue(state)
  document.dispatchEvent(new Event('visibilitychange', { bubbles: true }))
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
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
    document.body.innerHTML = ''
  })
  // Registered last, so it runs first: a mounted dashboard keeps listening to the event stream.
  enableAutoUnmount(afterEach)

  it('loads the config once (REF-3)', async () => {
    const wrapper = await mountWith(dashboard())
    expect(wrapper.fetchMock.mock.calls.filter(([url]) => url.includes('config'))).toHaveLength(1)
  })

  it('shows a pushed status without re-fetching the lists (REF-2, REF-3)', async () => {
    const wrapper = await mountWith(dashboard())
    wrapper.streams[0]!.push({
      ...dashboard(),
      status: { kind: 'polling', repo: 'group/app', at: '2026-12-16T08:00:00Z' },
      glabError: 'glab not authenticated',
    })
    await vi.waitFor(() => expect(wrapper.text()).toContain('Polling group/app…'))
    expect(wrapper.text()).toContain('glab not authenticated')
    expect(wrapper.text()).toContain('Fix login')
    expect(wrapper.dashboardFetches()).toHaveLength(1)
  })

  it('re-fetches the lists when the pushed revision is new (REF-3)', async () => {
    const wrapper = await mountWith(dashboard())
    const changed = dashboard({
      revision: 2,
      lists: [{ name: 'To review', mergeRequests: [{ ...mr, title: 'Fix logout' }] }],
    })
    wrapper.fetchMock.mockImplementation(async (url) =>
      Response.json(url.includes('config') ? config : changed),
    )
    const configFetches = () =>
      wrapper.fetchMock.mock.calls.filter(([url]) => url.includes('config')).length
    const before = configFetches()
    wrapper.streams[0]!.push(changed)
    await vi.waitFor(() => expect(wrapper.text()).toContain('Fix logout'))
    expect(wrapper.dashboardFetches()).toHaveLength(2)
    expect(configFetches()).toBe(before) // the config did not change
    wrapper.streams[0]!.push(changed) // the lists shown are of this revision now
    await flushPromises()
    expect(wrapper.dashboardFetches()).toHaveLength(2)
  })

  it('does not restart a re-fetch when a status of the same revision follows (REF-3)', async () => {
    const wrapper = await mountWith(dashboard())
    const changed = dashboard({
      revision: 2,
      lists: [{ name: 'To review', mergeRequests: [{ ...mr, title: 'Fix logout' }] }],
    })
    let answer!: (res: Response) => void
    wrapper.fetchMock.mockImplementation(async (url) =>
      url.includes('config')
        ? Response.json(config)
        : new Promise<Response>((resolve) => (answer = resolve)),
    )
    wrapper.streams[0]!.push(changed)
    await vi.waitFor(() => expect(wrapper.dashboardFetches()).toHaveLength(2))
    wrapper.streams[0]!.push({
      ...changed,
      status: { kind: 'polling', repo: 'group/app', at: '2026-12-16T08:00:00Z' },
    })
    await vi.waitFor(() => expect(wrapper.text()).toContain('Polling group/app…'))
    expect(wrapper.dashboardFetches()).toHaveLength(2)
    answer(Response.json(changed))
    await vi.waitFor(() => expect(wrapper.text()).toContain('Fix logout'))
  })

  // Also when it was added before this dashboard's first status: the config tells its own revision.
  it('shows a list that another tab added (REF-2, REF-4)', async () => {
    const wrapper = await mountWith(dashboard())
    const lists = [...config.lists, { ...config.lists[0]!, name: 'Mine' }]
    const changed = dashboard({
      revision: 2,
      configRevision: 2,
      lists: [
        ...dashboard().lists,
        { name: 'Mine', mergeRequests: [{ ...mr, title: 'Fix logout' }] },
      ],
    })
    wrapper.fetchMock.mockImplementation(async (url) =>
      Response.json(url.includes('config') ? { ...config, lists, revision: 2 } : changed),
    )
    wrapper.streams[0]!.push(changed)
    await vi.waitFor(() => expect(wrapper.text()).toContain('Fix logout'))
    expect(wrapper.text()).toContain('Mine')
  })

  it('holds no connection while hidden and reconnects when shown (REF-4)', async () => {
    const wrapper = await mountWith(dashboard())
    expect(wrapper.streams).toHaveLength(1)
    setVisibility('hidden')
    await flushPromises()
    expect(wrapper.streams[0]!.signal.aborted).toBe(true)
    expect(wrapper.streams).toHaveLength(1)
    setVisibility('visible')
    await vi.waitFor(() => expect(wrapper.streams).toHaveLength(2))
    expect(wrapper.streams[1]!.signal.aborted).toBe(false)
    await flushPromises()
    expect(wrapper.dashboardFetches()).toHaveLength(1) // REF-3: being shown again is no change
  })

  it('loads the lists once when the first status arrives before them (REF-3)', async () => {
    const answers: ((res: Response) => void)[] = []
    const wrapper = await mountWith(() => new Promise((answer) => answers.push(answer)))
    const invalidate = vi.spyOn(QueryClient.prototype, 'invalidateQueries')
    wrapper.streams[0]!.push(dashboard())
    await vi.waitFor(() => expect(invalidate).toHaveBeenCalled()) // the status was first
    answers.forEach((answer) => answer(Response.json(dashboard())))
    await vi.waitFor(() => expect(wrapper.text()).toContain('Fix login'))
    expect(wrapper.dashboardFetches()).toHaveLength(1)
  })

  it('shows a banner when the event stream cannot connect (REF-2)', async () => {
    vi.stubGlobal('fetch', async (url: string) =>
      url.includes('events')
        ? new Response('', { status: 502, statusText: 'Bad Gateway' })
        : Response.json(url.includes('config') ? config : dashboard()),
    )
    const wrapper = mount(DashboardPage, {
      global: {
        plugins: [OpenVue, [VueQueryPlugin, { queryClient: new QueryClient(queryClientConfig) }]],
      },
    })
    await vi.waitFor(() => expect(wrapper.text()).toContain('Backend request failed: Bad Gateway'))
  })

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

  it('shows rows of polled repos and a loading indicator until all are polled (MR-7)', async () => {
    const repos: RepoStatus[] = [
      { name: 'group/app', source: 'manual', lastUpdated: '2026-12-16T08:00:00Z', error: null },
      { name: 'group/lib', source: 'manual', lastUpdated: null, error: null },
    ]
    const loading = await mountWith(dashboard({ repos }))
    expect(loading.find('[aria-label="Loading"]').exists()).toBe(true)
    expect(loading.findAll('[aria-label="Loading"]')).toHaveLength(1)
    expect(loading.text()).toContain('Fix login')
    repos[1] = { ...repos[1]!, error: 'boom' }
    expect((await mountWith(dashboard({ repos }))).find('[aria-label="Loading"]').exists()).toBe(
      false,
    )
  })

  it('shows the latest event in a status line that unfolds into the repos (MR-8)', async () => {
    const at = '2026-12-16T08:00:00Z'
    const wrapper = await mountWith(
      dashboard({
        status: { kind: 'polled', repo: 'group/app', at },
        repos: [
          { name: 'group/app', source: 'manual', lastUpdated: at, error: null },
          { name: 'group/lib', source: 'discovered', lastUpdated: null, error: null },
        ],
      }),
    )
    expect(wrapper.text()).toContain('Polled group/app')
    expect(wrapper.find(`time[datetime="${at}"]`).exists()).toBe(true)
    await wrapper.find('[aria-label="Toggle repo list"]').trigger('click')
    expect(wrapper.text()).toContain('group/app (manually added)')
    expect(wrapper.text()).toContain('group/lib (discovered): not polled yet')
  })

  it.each([
    [{ kind: 'discovering', repo: null, at: '2026-12-16T08:00:00Z' }, 'Discovering repos…'],
    [{ kind: 'polling', repo: 'group/app', at: '2026-12-16T08:00:00Z' }, 'Polling group/app…'],
  ] as const)('shows the %j event (MR-8)', async (status, text) => {
    expect((await mountWith(dashboard({ status }))).text()).toContain(text)
  })

  it('prompts to add a repo when none is configured (MR-9)', async () => {
    expect((await mountWith(dashboard({ repos: [] }))).text()).toContain('No repo configured')
  })

  it('shows discovering instead of the add-repo prompt during the first discovery (MR-8, MR-9)', async () => {
    const status = { kind: 'discovering', repo: null, at: '2026-12-16T08:00:00Z' } as const
    const text = (await mountWith(dashboard({ repos: [], status }))).text()
    expect(text).toContain('Discovering repos…')
    expect(text).not.toContain('No repo configured')
  })

  it('shows a banner for a discovery error (DISC-4)', async () => {
    const text = (await mountWith(dashboard({ discoveryError: 'no group access' }))).text()
    expect(text).toContain('Repo discovery failed: no group access')
  })

  it('folds a list but keeps its header (MR-18)', async () => {
    const wrapper = await mountWith(dashboard())
    const toggle = () => wrapper.find('[aria-label="Fold list"], [aria-label="Unfold list"]')
    expect(toggle().attributes('aria-expanded')).toBe('true')
    await toggle().trigger('click')
    expect(toggle().attributes('aria-label')).toBe('Unfold list')
    expect(toggle().attributes('aria-expanded')).toBe('false')
    expect(wrapper.find('tbody tr').isVisible()).toBe(false)
    expect(wrapper.text()).toContain('To review')
    await toggle().trigger('click')
    expect(wrapper.find('tbody tr').isVisible()).toBe(true)
  })

  it('shows the version in the footer (VER-3)', async () => {
    expect((await mountWith(dashboard())).text()).toContain('Version 1.2.3-abc')
  })

  it('shows a banner for a glab error (ERR-1)', async () => {
    const text = (await mountWith(dashboard({ glabError: 'glab not authenticated' }))).text()
    expect(text).toContain('glab not authenticated')
  })

  it('shows a banner naming a failed repo and its error (ERR-2)', async () => {
    const repos: RepoStatus[] = [
      { name: 'group/lib', source: 'manual', lastUpdated: null, error: '404 Not Found' },
    ]
    expect((await mountWith(dashboard({ repos }))).text()).toContain(
      'Polling group/lib failed: 404 Not Found',
    )
  })

  it('writes the conditions out under the list name (MR-14)', async () => {
    expect((await mountWith(dashboard())).find('[data-test="condition"]').text()).toMatch(
      /reviewer\s*is\s*me/,
    )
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
      lists: [config.lists[0]!, { name: 'Second', groups: [{ conditions: [] }] }],
    }

    it('appends a new list instead of overwriting one (MR-16)', async () => {
      const wrapper = await mountWith(dashboard(), undefined, two)
      await click(wrapper, 'Add list')
      await wrapper.find('[aria-label="List name"]').setValue('New')
      await click(wrapper, 'Save')
      await flushPromises()
      expect(putBody(wrapper).lists.map((l) => l.name)).toEqual(['To review', 'Second', 'New'])
    })

    it('addresses lists by config index and shows loading (MR-7, MR-15)', async () => {
      const wrapper = await mountWith(dashboard(), undefined, two)
      expect(wrapper.text()).toContain('Second')
      expect(wrapper.findAll('[aria-label="Loading"]').length).toBe(2)
      await wrapper.findAll('[aria-label="Edit list"]')[1]!.trigger('click')
      await wrapper.find('[aria-label="List name"]').setValue('Renamed')
      await click(wrapper, 'Save')
      await flushPromises()
      expect(putBody(wrapper).lists.map((l) => l.name)).toEqual(['To review', 'Renamed'])
    })
  })
})
