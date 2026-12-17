import { afterEach, describe, expect, it, vi } from 'vitest'
import { customFetch } from '../fetcher'

const stubFetch = (impl: () => Promise<Response>) => vi.stubGlobal('fetch', vi.fn(impl))

describe('customFetch (API-4)', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('resolves with the parsed body', async () => {
    stubFetch(async () => Response.json({ a: 1 }))
    await expect(customFetch('/api/x', {})).resolves.toEqual({ a: 1 })
  })

  it('rejects with the problem body', async () => {
    const problem = { title: 'Bad Request', status: 400, detail: 'nope' }
    stubFetch(async () => Response.json(problem, { status: 400 }))
    await expect(customFetch('/api/x', {})).rejects.toEqual(problem)
  })

  it('rejects with a problem when the body is not JSON', async () => {
    stubFetch(async () => new Response('', { status: 502, statusText: 'Bad Gateway' }))
    await expect(customFetch('/api/x', {})).rejects.toEqual({ title: 'Bad Gateway', status: 502 })
  })

  it('hands an event stream to the caller unparsed', async () => {
    const stream = new Response('data: {}\n\n', {
      headers: { 'Content-Type': 'text/event-stream' },
    })
    stubFetch(async () => stream)
    await expect(customFetch('/api/events', {})).resolves.toBe(stream)
  })

  it('rejects with a problem when the network fails', async () => {
    stubFetch(() => Promise.reject(new TypeError('fetch failed')))
    await expect(customFetch('/api/x', {})).rejects.toMatchObject({ status: 0 })
  })
})
