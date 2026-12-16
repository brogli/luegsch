import { describe, expect, it } from 'vitest'
import { reactive } from 'vue'
import { mount, type VueWrapper } from '@vue/test-utils'
import OpenVue from 'openvue/config'
import InputNumber from 'openvue/inputnumber'
import InputText from 'openvue/inputtext'
import Listbox from 'openvue/listbox'
import type { Condition, ConditionGroup } from '@/api/generated/api'
import ConditionChips from '../ConditionChips.vue'

const mountGroups = (groups: ConditionGroup[], editable = true) =>
  mount(ConditionChips, {
    props: { modelValue: reactive(groups), editable },
    global: { plugins: [OpenVue], stubs: { teleport: true } },
  })

const mountWith = (conditions: Condition[]) => mountGroups([{ conditions }])

// The chips and operators as one line of text.
const line = (w: VueWrapper) => {
  const texts: string[] = []
  const walker = document.createTreeWalker(w.element, NodeFilter.SHOW_TEXT)
  while (walker.nextNode()) texts.push(walker.currentNode.textContent!.trim())
  return texts.filter(Boolean).join(' ')
}

const clickButton = (w: VueWrapper, label: string, nth = 0) =>
  w
    .findAll('button')
    .filter((b) => [b.text(), b.attributes('aria-label'), b.attributes('title')].includes(label))
    [nth]!.trigger('click')

const part = (w: VueWrapper, name: string) => w.find(`[data-part="${name}"]`)

const toReview: Condition[] = [
  { fact: 'reviewer', user: 'me', negated: false },
  { fact: 'approved_by', user: 'alice', negated: true },
  { fact: 'draft', negated: true },
]

describe('ConditionChips', () => {
  it('shows each condition as fact, is or is not, and parameter (MR-14)', () => {
    const w = mountGroups(
      [{ conditions: [...toReview, { fact: 'approvals_at_least', count: 2, negated: false }] }],
      false,
    )
    expect(line(w)).toBe(
      'reviewer is me AND approved by is not alice AND is not draft AND approvals ≥ 2',
    )
    expect(w.findAll('[data-test="condition"]')).toHaveLength(4)
    expect(w.findAll('button')).toHaveLength(0)
  })

  it('joins groups with OR and brackets multi-condition groups (MR-14, COND-1)', () => {
    const w = mountGroups(
      [
        {
          conditions: [
            { fact: 'author', user: 'me', negated: false },
            { fact: 'draft', negated: false },
          ],
        },
        { conditions: [{ fact: 'mentioned', user: 'anybody', negated: false }] },
        { conditions: [] },
      ],
      false,
    )
    expect(line(w)).toBe('( author is me AND is draft ) OR mentioned is anybody OR all open MRs')
  })

  it('toggles is and is not in place (MR-11)', async () => {
    const conditions: Condition[] = [{ fact: 'draft', negated: false }]
    const w = mountWith(conditions)
    await part(w, 'negation').trigger('click')
    expect(conditions[0]?.negated).toBe(true)
    expect(line(w)).toContain('is not draft')
  })

  it('changes the fact in a popup, defaulting a user fact to me (MR-11, COND-3)', async () => {
    const conditions: Condition[] = [{ fact: 'draft', negated: true }]
    const w = mountWith(conditions)
    await part(w, 'fact').trigger('click')
    await w.findComponent(Listbox).vm.$emit('update:modelValue', 'reviewer')
    expect(conditions[0]).toEqual({ fact: 'reviewer', negated: true, user: 'me' })
    expect(part(w, 'parameter').text()).toBe('me')
  })

  it('takes me, anybody or a typed username (MR-11, COND-3)', async () => {
    const conditions: Condition[] = [{ fact: 'author', negated: false, user: 'me' }]
    const w = mountWith(conditions)
    await part(w, 'parameter').trigger('click')
    const field = w.findComponent(InputText)
    await field.setValue('me')
    expect((field.element as HTMLInputElement).value).toBe('me')
    await field.setValue('meier')
    expect(conditions[0]?.user).toBe('meier')
    await w.findComponent(Listbox).vm.$emit('update:modelValue', 'anybody')
    expect(conditions[0]?.user).toBe('anybody')
  })

  it('takes a number for approvals_at_least and drops the user (MR-11, COND-2)', async () => {
    const conditions: Condition[] = [{ fact: 'author', negated: false, user: 'me' }]
    const w = mountWith(conditions)
    await part(w, 'fact').trigger('click')
    await w.findComponent(Listbox).vm.$emit('update:modelValue', 'approvals_at_least')
    expect(conditions[0]).toEqual({ fact: 'approvals_at_least', negated: false, count: 1 })
    await part(w, 'parameter').trigger('click')
    expect(w.findComponent(InputNumber).exists()).toBe(true)
  })

  it('keeps a count when its field is cleared (MR-11)', async () => {
    const w = mountWith([{ fact: 'approvals_at_least', negated: false, count: 2 }])
    await part(w, 'parameter').trigger('click')
    expect(w.findComponent(InputNumber).props('allowEmpty')).toBe(false)
  })

  it('has no parameter for draft, mergeable and has_unresolved_thread (MR-11, COND-2)', () => {
    const w = mountWith([{ fact: 'has_unresolved_thread', negated: false }])
    expect(w.find('[data-part="parameter"]').exists()).toBe(false)
  })

  it('adds and removes conditions (MR-11)', async () => {
    const conditions: Condition[] = [{ fact: 'draft', negated: true }]
    const w = mountWith(conditions)
    await clickButton(w, 'Add condition')
    expect(conditions).toHaveLength(2)
    await part(w, 'fact').trigger('click')
    await clickButton(w, 'Remove condition')
    expect(conditions).toEqual([{ fact: 'draft', negated: false }])
  })

  it('adds conditions to any group, adds groups, drops emptied ones but keeps one (MR-11, COND-1)', async () => {
    const groups: ConditionGroup[] = [{ conditions: [{ fact: 'draft', negated: false }] }]
    const w = mountGroups(groups)
    await clickButton(w, 'Add OR group')
    expect(groups).toHaveLength(2)
    await clickButton(w, 'Add condition', 0)
    expect(groups.map((g) => g.conditions.length)).toEqual([2, 1])
    await w.findAll('[data-part="fact"]')[1]!.trigger('click')
    await clickButton(w, 'Remove condition')
    await w.findAll('[data-part="fact"]')[1]!.trigger('click')
    await clickButton(w, 'Remove condition')
    expect(groups).toHaveLength(1)
    await part(w, 'fact').trigger('click')
    await clickButton(w, 'Remove condition')
    expect(groups).toEqual([{ conditions: [] }])
  })

  it('splits a group on AND and merges groups on OR (MR-19)', async () => {
    const groups: ConditionGroup[] = [{ conditions: [...toReview] }]
    const w = mountGroups(groups)
    await clickButton(w, 'AND', 1)
    expect(groups).toEqual([
      { conditions: toReview.slice(0, 2) },
      { conditions: toReview.slice(2) },
    ])
    await clickButton(w, 'OR')
    expect(groups).toEqual([{ conditions: toReview }])
  })
})
