<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Button from 'openvue/button'
import InputNumber from 'openvue/inputnumber'
import InputText from 'openvue/inputtext'
import Select from 'openvue/select'
import ToggleSwitch from 'openvue/toggleswitch'
import { ConditionFact, type Condition, type ConditionGroup } from '@/api/generated/api'

const { t } = useI18n()

// COND-1, MR-11: OR of AND groups. Mutates in place (the parent owns a draft).
const groups = defineModel<ConditionGroup[]>({ required: true })

const facts = Object.values(ConditionFact).map((value) => ({ value, label: t(`fact.${value}`) }))
const userFacts: ConditionFact[] = [
  'author',
  'reviewer',
  'approved_by',
  'awaiting_reply_from',
  'requested_changes_by',
  'mentioned',
]
const userChoices = [
  { label: t('editor.me'), value: 'me' },
  { label: t('editor.anybody'), value: 'anybody' },
  { label: t('editor.otherUser'), value: 'username' },
]

const userChoice = (c: Condition) => (c.user === 'me' || c.user === 'anybody' ? c.user : 'username')

const setFact = (c: Condition, fact: ConditionFact) => {
  c.fact = fact
  delete c.user
  delete c.count
  if (userFacts.includes(fact)) c.user = 'me'
  if (fact === 'approvals_at_least') c.count = 1
}
const setUserChoice = (c: Condition, choice: string) => {
  c.user = choice === 'username' ? '' : choice
}
const add = (g: ConditionGroup) => g.conditions.push({ fact: 'draft', negated: false })
const addGroup = () => groups.value.push({ conditions: [] })
</script>

<template>
  <div class="flex flex-col gap-2">
    <template v-for="(g, gi) in groups" :key="gi">
      <div v-if="gi" data-test="or" class="text-sm font-semibold text-surface-500">
        {{ t('editor.or') }}
      </div>
      <div data-test="group" class="flex flex-col gap-2 rounded border border-surface-200 p-2">
        <div
          v-for="(c, i) in g.conditions"
          :key="i"
          data-test="condition"
          class="flex flex-wrap items-center gap-2"
        >
          <Select
            :model-value="c.fact"
            :options="facts"
            option-label="label"
            option-value="value"
            :aria-label="t('editor.fact')"
            @update:model-value="setFact(c, $event)"
          />
          <label class="flex items-center gap-1 text-sm">
            <ToggleSwitch v-model="c.negated" /> {{ t('editor.not') }}
          </label>
          <template v-if="userFacts.includes(c.fact)">
            <Select
              :model-value="userChoice(c)"
              :options="userChoices"
              option-label="label"
              option-value="value"
              :aria-label="t('editor.user')"
              @update:model-value="setUserChoice(c, $event)"
            />
            <InputText
              v-if="userChoice(c) === 'username'"
              v-model="c.user"
              :placeholder="t('editor.usernamePlaceholder')"
              :aria-label="t('editor.username')"
            />
          </template>
          <InputNumber
            v-else-if="c.fact === 'approvals_at_least'"
            v-model="c.count"
            :min="0"
            :aria-label="t('editor.count')"
          />
          <Button
            icon="oi oi-trash"
            severity="secondary"
            text
            :aria-label="t('editor.remove')"
            @click="g.conditions.splice(i, 1)"
          />
        </div>
        <div class="flex gap-2">
          <Button
            :label="t('editor.add')"
            icon="oi oi-plus"
            severity="secondary"
            text
            @click="add(g)"
          />
          <Button
            v-if="groups.length > 1"
            :label="t('editor.removeGroup')"
            icon="oi oi-trash"
            severity="secondary"
            text
            class="ml-auto"
            @click="groups.splice(gi, 1)"
          />
        </div>
      </div>
    </template>
    <Button
      :label="t('editor.addGroup')"
      icon="oi oi-plus"
      severity="secondary"
      text
      class="self-start"
      @click="addGroup"
    />
  </div>
</template>
