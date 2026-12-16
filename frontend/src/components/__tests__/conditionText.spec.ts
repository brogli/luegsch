import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { describeConditions } from '@/conditionText'

const t = i18n.global.t

describe('describeConditions', () => {
  it('writes conditions out in words (MR-14)', () => {
    expect(
      describeConditions(
        [
          { fact: 'reviewer', user: 'me', negated: false },
          { fact: 'approved_by', user: 'me', negated: true },
        ],
        t,
      ),
    ).toBe('Reviewer is me AND approved by not me')
    expect(
      describeConditions(
        [
          { fact: 'approvals_at_least', count: 2, negated: true },
          { fact: 'draft', negated: true },
        ],
        t,
      ),
    ).toBe('Fewer than 2 approvals AND not draft')
  })

  it('says all open MRs without conditions (MR-14)', () => {
    expect(describeConditions([], t)).toBe('All open MRs')
  })
})
