import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import OpenVue from 'openvue/config'
import type { Config } from '@/api/generated/api'
import SettingsDialog from '../SettingsDialog.vue'

const config: Config = {
  username: '',
  pollingIntervalSeconds: 60,
  repos: ['group/app'],
  lists: [{ name: 'To review', conditions: [{ fact: 'draft', negated: false }] }],
}

const setup = async (putResponse: Response) => {
  const fetchMock = vi.fn<(url: string, init?: RequestInit) => Promise<Response>>(
    async (_url, init) => (init?.method === 'PUT' ? putResponse : Response.json(config)),
  )
  vi.stubGlobal('fetch', fetchMock)
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const invalidate = vi.spyOn(queryClient, 'invalidateQueries')
  const wrapper = mount(SettingsDialog, {
    props: { visible: true },
    global: { plugins: [OpenVue, [VueQueryPlugin, { queryClient }]], stubs: { teleport: true } },
  })
  await flushPromises()
  return { wrapper, fetchMock, invalidate }
}

const click = (w: Awaited<ReturnType<typeof setup>>['wrapper'], label: string) =>
  w
    .findAll('button')
    .find((b) => b.text() === label)!
    .trigger('click')

describe('SettingsDialog', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('PUTs the whole config with the edits, then closes and invalidates (MR-13)', async () => {
    const { wrapper, fetchMock, invalidate } = await setup(Response.json(config))
    await wrapper.find('[aria-label="New repo"]').setValue('group/other')
    await click(wrapper, 'Add repo')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    const put = fetchMock.mock.calls.find(([, init]) => init?.method === 'PUT')!
    const body = JSON.parse(put[1]!.body as string) as Config
    expect(body.repos).toEqual(['group/app', 'group/other'])
    expect(body.lists).toEqual(config.lists)
    expect(invalidate).toHaveBeenCalled()
    expect(wrapper.emitted('update:visible')).toEqual([[false]])
  })

  it('builds the draft from a fresh fetch, not the stale cache (MR-13)', async () => {
    const { wrapper, fetchMock } = await setup(Response.json(config))
    const fresh = { ...config, lists: [] }
    fetchMock.mockImplementation(async (_url, init) =>
      init?.method === 'PUT' ? Response.json(fresh) : Response.json(fresh),
    )
    await wrapper.setProps({ visible: false })
    await wrapper.setProps({ visible: true })
    await flushPromises()
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    const put = fetchMock.mock.calls.find(([, init]) => init?.method === 'PUT')!
    expect(JSON.parse(put[1]!.body as string).lists).toEqual([])
  })

  it('shows the problem detail on 400 and stays open (API-4)', async () => {
    const { wrapper, invalidate } = await setup(
      Response.json(
        { title: 'Bad Request', status: 400, detail: 'repo "x" is invalid' },
        { status: 400, headers: { 'Content-Type': 'application/problem+json' } },
      ),
    )
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('repo "x" is invalid')
    expect(invalidate).not.toHaveBeenCalled()
    expect(wrapper.emitted('update:visible')).toBeUndefined()
  })
})
