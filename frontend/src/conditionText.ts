import type { Condition } from '@/api/generated/api'

// MR-14: [positive, negated] phrase per fact; U = user, N = count.
const phrases: Record<Condition['fact'], (c: Condition) => [string, string]> = {
  author: (c) => [`author is ${c.user}`, `author is not ${c.user}`],
  reviewer: (c) => [`reviewer is ${c.user}`, `reviewer is not ${c.user}`],
  approved_by: (c) => [`approved by ${c.user}`, `approved by not ${c.user}`],
  approvals_at_least: (c) => [`at least ${c.count} approvals`, `fewer than ${c.count} approvals`],
  has_unresolved_thread: () => ['has unresolved threads', 'has no unresolved threads'],
  awaiting_reply: (c) => [`awaiting reply from ${c.user}`, `not awaiting reply from ${c.user}`],
  draft: () => ['draft', 'not draft'],
}

export const describeConditions = (conditions: Condition[]) => {
  if (!conditions.length) return 'All open MRs'
  const text = conditions.map((c) => phrases[c.fact](c)[c.negated ? 1 : 0]).join(' AND ')
  return text.charAt(0).toUpperCase() + text.slice(1)
}
