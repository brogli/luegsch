import { describe, expect, it } from 'vitest'
import { ConditionFact } from '@/api/generated/api'
import { i18n } from '@/i18n'

const { t, te } = i18n.global

describe('messages', () => {
  it('name every fact for the editor and the condition text (TECH-7, MR-14)', () => {
    for (const fact of Object.values(ConditionFact)) {
      for (const key of [`fact.${fact}`, `condition.${fact}`, `condition.${fact}_not`])
        expect(te(key)).toBe(true)
    }
  })

  it('name every pipeline status (TECH-7)', () => {
    for (const status of [
      'created',
      'waiting_for_resource',
      'preparing',
      'pending',
      'running',
      'success',
      'failed',
      'canceled',
      'skipped',
      'manual',
      'scheduled',
    ])
      expect(te(`pipeline.${status}`) && t(`pipeline.${status}`) !== status).toBe(true)
    expect(te('pipeline.unknown')).toBe(true)
    expect(te('pipeline.no_such_status')).toBe(false)
  })
})
