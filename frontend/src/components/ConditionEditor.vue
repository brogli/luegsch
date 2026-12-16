<script setup lang="ts">
import Button from 'openvue/button'
import InputNumber from 'openvue/inputnumber'
import InputText from 'openvue/inputtext'
import Select from 'openvue/select'
import ToggleSwitch from 'openvue/toggleswitch'
import { ConditionFact, type Condition } from '@/api/generated/api'

// COND-1: flat AND list. Mutates the conditions in place (the parent owns a draft).
const conditions = defineModel<Condition[]>({ required: true })

const facts = Object.values(ConditionFact)
const userFacts: ConditionFact[] = ['author', 'reviewer', 'approved_by', 'awaiting_reply']
const userChoices = [
  { label: 'me', value: 'me' },
  { label: 'anybody', value: 'anybody' },
  { label: 'username', value: 'username' },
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
const add = () => conditions.value.push({ fact: 'draft', negated: false })
</script>

<template>
  <div class="flex flex-col gap-2">
    <div
      v-for="(c, i) in conditions"
      :key="i"
      data-test="condition"
      class="flex flex-wrap items-center gap-2"
    >
      <Select
        :model-value="c.fact"
        :options="facts"
        aria-label="Fact"
        @update:model-value="setFact(c, $event)"
      />
      <label class="flex items-center gap-1 text-sm">
        <ToggleSwitch v-model="c.negated" /> NOT
      </label>
      <template v-if="userFacts.includes(c.fact)">
        <Select
          :model-value="userChoice(c)"
          :options="userChoices"
          option-label="label"
          option-value="value"
          aria-label="User"
          @update:model-value="setUserChoice(c, $event)"
        />
        <InputText
          v-if="userChoice(c) === 'username'"
          v-model="c.user"
          placeholder="GitLab username"
          aria-label="Username"
        />
      </template>
      <InputNumber
        v-else-if="c.fact === 'approvals_at_least'"
        v-model="c.count"
        :min="0"
        aria-label="Count"
      />
      <Button
        icon="oi oi-trash"
        severity="secondary"
        text
        aria-label="Remove condition"
        @click="conditions.splice(i, 1)"
      />
    </div>
    <Button
      label="Add condition"
      icon="oi oi-plus"
      severity="secondary"
      text
      class="self-start"
      @click="add"
    />
  </div>
</template>
