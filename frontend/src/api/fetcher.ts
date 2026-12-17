import type { Problem } from './generated/api'

// Orval mutator: resolves with the typed body, rejects with a Problem (API-4).
export const customFetch = async <T>(url: string, init: RequestInit): Promise<T> => {
  const res = await fetch(url, init).catch(() => Response.error())
  // An event stream is read by the generated stream client, not parsed here.
  if (res.ok && res.headers.get('Content-Type')?.startsWith('text/event-stream')) return res as T
  const body: unknown = await res.json().catch(() => undefined)
  if (!res.ok) {
    throw (body ?? { title: res.statusText || 'Request failed', status: res.status }) as Problem
  }
  return body as T
}
