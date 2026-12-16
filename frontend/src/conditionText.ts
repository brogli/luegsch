import type { ConditionGroup } from '@/api/generated/api'

// MR-14
export const describeConditions = (
  groups: ConditionGroup[],
  t: (key: string, named?: Record<string, unknown>) => string,
) => {
  const describeGroup = ({ conditions }: ConditionGroup) => {
    if (!conditions.length) return t('condition.none')
    const text = conditions
      .map((c) =>
        t(`condition.${c.fact}${c.negated ? '_not' : ''}`, { user: c.user, count: c.count }),
      )
      .join(t('condition.and'))
    return groups.length > 1 && conditions.length > 1 ? `(${text})` : text
  }
  const text = groups.length
    ? groups.map(describeGroup).join(t('condition.or'))
    : t('condition.none')
  return text.replace(/\p{L}/u, (c) => c.toUpperCase())
}
