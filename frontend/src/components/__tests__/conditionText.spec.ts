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

  it('words requested_changes_by and mergeable (MR-14)', () => {
    expect(
      describeConditions(
        [
          { fact: 'requested_changes_by', user: 'me', negated: true },
          { fact: 'mergeable', negated: true },
        ],
        t,
      ),
    ).toBe('Changes requested by not me AND not mergeable')
  })

  it('says all open MRs without conditions (MR-14)', () => {
    expect(describeConditions([], t)).toBe('All open MRs')
  })
})
