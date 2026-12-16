import { describe, expect, it } from 'vitest'
import { describeConditions } from '@/conditionText'

describe('describeConditions', () => {
  it('writes conditions out in words (MR-14)', () => {
    expect(
      describeConditions([
        { fact: 'reviewer', user: 'me', negated: false },
        { fact: 'approved_by', user: 'me', negated: true },
      ]),
    ).toBe('Reviewer is me AND approved by not me')
    expect(
      describeConditions([
        { fact: 'approvals_at_least', count: 2, negated: true },
        { fact: 'draft', negated: true },
      ]),
    ).toBe('Fewer than 2 approvals AND not draft')
  })

  it('says all open MRs without conditions (MR-14)', () => {
    expect(describeConditions([])).toBe('All open MRs')
  })
})
