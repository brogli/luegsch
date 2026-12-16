<script setup lang="ts">
import { computed, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import Button from 'openvue/button'
import InputNumber from 'openvue/inputnumber'
import InputText from 'openvue/inputtext'
import Listbox from 'openvue/listbox'
import Popover from 'openvue/popover'
import { ConditionFact, type Condition } from '@/api/generated/api'
import EditablePart from './EditablePart.vue'

// What each fact takes as parameter (COND-2) and the words for its negation (MR-14); default: none, "is".
const traits: Partial<Record<ConditionFact, { param?: 'user' | 'count'; verb?: string }>> = {
  author: { param: 'user' },
  reviewer: { param: 'user' },
  approved_by: { param: 'user' },
  awaiting_reply_from: { param: 'user' },
  requested_changes_by: { param: 'user' },
  mentioned: { param: 'user' },
  approvals_at_least: { param: 'count', verb: 'atLeast' },
  has_unresolved_thread: { verb: 'has' },
}

const { t } = useI18n()

// MR-11, MR-14, MR-21: one condition; editing keeps every part's place and size. Mutates in place.
const c = defineModel<Condition>({ required: true })
defineProps<{ editable?: boolean }>()
const emit = defineEmits<{ remove: [] }>()

const factPopover = useTemplateRef('factPopover')
const parameterPopover = useTemplateRef('parameterPopover')

const facts = Object.values(ConditionFact).map((value) => ({ value, label: t(`fact.${value}`) }))
const users = [
  { label: t('editor.me'), value: 'me' },
  { label: t('editor.anybody'), value: 'anybody' },
]

const param = computed(() => traits[c.value.fact]?.param)
const isUsername = computed(() => !users.some((u) => u.value === c.value.user))
// Own state while typing, so a name starting with "me" is not taken for me.
const username = ref('')
const paramText = computed(() => {
  if (param.value === 'count') return c.value.count
  return isUsername.value ? c.value.user || t('editor.otherUser') : t(`editor.${c.value.user}`)
})
// The key is condition.<verb> or condition.<verb>Not, e.g. condition.isNot.
const negation = computed(() =>
  t(`condition.${traits[c.value.fact]?.verb ?? 'is'}${c.value.negated ? 'Not' : ''}`),
)

const setFact = (fact: ConditionFact | null) => {
  if (!fact) return
  c.value.fact = fact
  delete c.value.user
  delete c.value.count
  if (traits[fact]?.param === 'user') c.value.user = 'me'
  if (traits[fact]?.param === 'count') c.value.count = 1
  factPopover.value!.hide()
}
const setUser = (user: string | null) => {
  if (!user) return
  c.value.user = user
  parameterPopover.value!.hide()
}
const remove = () => {
  factPopover.value!.hide()
  emit('remove')
}
</script>

<template>
  <span
    data-test="condition"
    class="inline-flex items-center rounded-full bg-surface-100 px-1.5 dark:bg-surface-800"
  >
    <!-- MR-14: a fact with a parameter reads "fact is parameter"; one without reads "is fact". -->
    <template v-if="!param">
      <EditablePart
        :editable
        data-part="negation"
        :class="
          c.negated ? 'text-red-600 dark:text-red-400' : 'text-surface-400 dark:text-surface-500'
        "
        :title="editable ? t('editor.toggleNegation') : undefined"
        @click="c.negated = !c.negated"
      >
        {{ negation }}
      </EditablePart>
    </template>
    <EditablePart
      :editable
      data-part="fact"
      class="text-surface-700 dark:text-surface-200"
      @click="factPopover!.toggle($event)"
    >
      {{ t(`fact.${c.fact}`) }}
    </EditablePart>
    <template v-if="param">
      <EditablePart
        :editable
        data-part="negation"
        :class="
          c.negated ? 'text-red-600 dark:text-red-400' : 'text-surface-400 dark:text-surface-500'
        "
        :title="editable ? t('editor.toggleNegation') : undefined"
        @click="c.negated = !c.negated"
      >
        {{ negation }}
      </EditablePart>
      <EditablePart
        :editable
        data-part="parameter"
        class="font-medium text-primary"
        @click="parameterPopover!.toggle($event)"
      >
        {{ paramText }}
      </EditablePart>
    </template>
    <template v-if="editable">
      <Popover ref="factPopover">
        <div class="flex flex-col gap-2">
          <Listbox
            :model-value="c.fact"
            :options="facts"
            option-label="label"
            option-value="value"
            scroll-height="none"
            @update:model-value="setFact"
          />
          <Button
            :label="t('editor.remove')"
            icon="oi oi-trash"
            severity="danger"
            text
            size="small"
            @click="remove"
          />
        </div>
      </Popover>
      <Popover ref="parameterPopover" @show="username = isUsername ? (c.user ?? '') : ''">
        <InputNumber
          v-if="param === 'count'"
          v-model="c.count"
          :min="0"
          :allow-empty="false"
          :aria-label="t('editor.count')"
          size="small"
        />
        <div v-else class="flex flex-col gap-2">
          <Listbox
            :model-value="c.user"
            :options="users"
            option-label="label"
            option-value="value"
            @update:model-value="setUser"
          />
          <InputText
            v-model="username"
            :placeholder="t('editor.usernamePlaceholder')"
            :aria-label="t('editor.username')"
            size="small"
            @update:model-value="c.user = $event ?? ''"
          />
        </div>
      </Popover>
    </template>
  </span>
</template>
