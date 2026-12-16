import type { Condition } from '@/api/generated/api'

// MR-14
export const describeConditions = (
  conditions: Condition[],
  t: (key: string, named?: Record<string, unknown>) => string,
) => {
  if (!conditions.length) return t('condition.none')
  const text = conditions
    .map((c) =>
      t(`condition.${c.fact}${c.negated ? '_not' : ''}`, { user: c.user, count: c.count }),
    )
    .join(t('condition.and'))
  return text.charAt(0).toUpperCase() + text.slice(1)
}
