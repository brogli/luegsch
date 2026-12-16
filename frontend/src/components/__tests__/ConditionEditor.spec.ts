import { describe, expect, it } from 'vitest'
import { reactive } from 'vue'
import { mount } from '@vue/test-utils'
import OpenVue from 'openvue/config'
import Select from 'openvue/select'
import InputNumber from 'openvue/inputnumber'
import InputText from 'openvue/inputtext'
import type { Condition, ConditionGroup } from '@/api/generated/api'
import ConditionEditor from '../ConditionEditor.vue'

const mountGroups = (groups: ConditionGroup[]) =>
  mount(ConditionEditor, {
    props: { modelValue: reactive(groups) },
    global: { plugins: [OpenVue] },
  })

const mountWith = (conditions: Condition[]) => mountGroups([{ conditions }])

describe('ConditionEditor', () => {
  it('offers a user choice for user facts, defaulting to me (MR-11, COND-3)', async () => {
    const conditions: Condition[] = [{ fact: 'draft', negated: false }]
    const w = mountWith(conditions)
    await w.findComponent(Select).vm.$emit('update:modelValue', 'reviewer')
    expect(conditions[0]).toEqual({ fact: 'reviewer', negated: false, user: 'me' })
    expect(w.findAllComponents(Select)).toHaveLength(2)
    expect(w.findComponent(InputText).exists()).toBe(false)
  })

  it('shows a username field when "username" is chosen (MR-11, COND-3)', async () => {
    const conditions: Condition[] = [{ fact: 'author', negated: false, user: 'me' }]
    const w = mountWith(conditions)
    await w.findAllComponents(Select)[1]!.vm.$emit('update:modelValue', 'username')
    expect(w.findComponent(InputText).exists()).toBe(true)
    await w.findComponent(InputText).setValue('alice')
    expect(conditions[0]?.user).toBe('alice')
  })

  it('offers a number for approvals_at_least and drops the user (MR-11, COND-2)', async () => {
    const conditions: Condition[] = [{ fact: 'author', negated: false, user: 'me' }]
    const w = mountWith(conditions)
    await w.findComponent(Select).vm.$emit('update:modelValue', 'approvals_at_least')
    expect(conditions[0]).toEqual({ fact: 'approvals_at_least', negated: false, count: 1 })
    expect(w.findComponent(InputNumber).exists()).toBe(true)
  })

  it('offers no parameter for draft and has_unresolved_thread (MR-11)', async () => {
    const w = mountWith([{ fact: 'has_unresolved_thread', negated: false }])
    expect(w.findAllComponents(Select)).toHaveLength(1)
    expect(w.findComponent(InputNumber).exists()).toBe(false)
    expect(w.findComponent(InputText).exists()).toBe(false)
  })

  it('requested_changes_by takes a user, mergeable none (COND-2)', async () => {
    const conditions: Condition[] = [{ fact: 'draft', negated: false }]
    const w = mountWith(conditions)
    await w.findComponent(Select).vm.$emit('update:modelValue', 'requested_changes_by')
    expect(conditions[0]).toEqual({ fact: 'requested_changes_by', negated: false, user: 'me' })
    await w.findComponent(Select).vm.$emit('update:modelValue', 'mergeable')
    expect(conditions[0]).toEqual({ fact: 'mergeable', negated: false })
  })

  it('adds and removes condition rows (COND-1)', async () => {
    const conditions: Condition[] = [{ fact: 'draft', negated: true }]
    const w = mountWith(conditions)
    await w
      .findAll('button')
      .find((b) => b.text() === 'Add condition')!
      .trigger('click')
    expect(conditions).toHaveLength(2)
    await w.find('[aria-label="Remove condition"]').trigger('click')
    expect(conditions).toEqual([{ fact: 'draft', negated: false }])
  })

  it('takes a user for mentioned (COND-2)', async () => {
    const conditions: Condition[] = [{ fact: 'draft', negated: false }]
    const w = mountWith(conditions)
    await w.findComponent(Select).vm.$emit('update:modelValue', 'mentioned')
    expect(conditions[0]).toEqual({ fact: 'mentioned', negated: false, user: 'me' })
  })

  it('adds and removes groups separated by OR, keeping at least one (MR-11, COND-1)', async () => {
    const groups: ConditionGroup[] = [{ conditions: [] }]
    const w = mountGroups(groups)
    expect(w.find('[aria-label="Remove group"]').exists()).toBe(false)
    expect(w.find('[data-test="or"]').exists()).toBe(false)
    await w
      .findAll('button')
      .find((b) => b.text() === 'Add OR group')!
      .trigger('click')
    expect(groups).toHaveLength(2)
    expect(w.findAll('[data-test="group"]')).toHaveLength(2)
    expect(w.find('[data-test="or"]').text()).toBe('OR')
    await w
      .findAll('button')
      .find((b) => b.text() === 'Remove group')!
      .trigger('click')
    expect(groups).toHaveLength(1)
  })
})
