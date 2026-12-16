import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import type { Condition } from '@/api/generated/api'
import { describeConditions as describe_ } from '@/conditionText'

const describeConditions = (conditions: Condition[], t: typeof i18n.global.t) =>
  describe_([{ conditions }], t)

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

  it('joins groups with OR and brackets multi-condition groups (MR-14, COND-1)', () => {
    expect(
      describe_(
        [
          {
            conditions: [
              { fact: 'author', user: 'me', negated: false },
              { fact: 'draft', negated: false },
            ],
          },
          { conditions: [{ fact: 'mentioned', user: 'me', negated: false }] },
          { conditions: [] },
        ],
        t,
      ),
    ).toBe('(Author is me AND draft) OR mentioned me OR all open MRs')
  })

  it('words mentioned (MR-14)', () => {
    expect(describeConditions([{ fact: 'mentioned', user: 'bob', negated: true }], t)).toBe(
      'Not mentioned bob',
    )
  })
})
