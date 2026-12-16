<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { Condition, ConditionGroup } from '@/api/generated/api'
import ConditionChip from './ConditionChip.vue'
import EditablePart from './EditablePart.vue'

const { t } = useI18n()

// COND-1, MR-11, MR-14: OR of AND groups as chips, editable in place. Mutates in place (the parent owns a draft).
const groups = defineModel<ConditionGroup[]>({ required: true })
defineProps<{ editable?: boolean }>()

const bracketed = (g: ConditionGroup) => groups.value.length > 1 && g.conditions.length > 1
const newCondition = (): Condition => ({ fact: 'draft', negated: false })
const addGroup = () => groups.value.push({ conditions: [newCondition()] })
// An emptied group disappears, but the list keeps one: no groups would match nothing.
const remove = (gi: number, i: number) => {
  const g = groups.value[gi]!
  g.conditions.splice(i, 1)
  if (!g.conditions.length && groups.value.length > 1) groups.value.splice(gi, 1)
}
// MR-19: AND before condition i splits the group there; OR before group gi merges it into the previous one.
const split = (gi: number, i: number) =>
  groups.value.splice(gi + 1, 0, { conditions: groups.value[gi]!.conditions.splice(i) })
const merge = (gi: number) =>
  groups.value[gi - 1]!.conditions.push(...groups.value.splice(gi, 1)[0]!.conditions)
</script>

<template>
  <div class="flex flex-wrap items-center gap-1 text-sm font-normal text-surface-500">
    <template v-for="(g, gi) in groups" :key="gi">
      <EditablePart
        v-if="gi"
        :editable
        :title="editable ? t('editor.toggleOperator') : undefined"
        @click="merge(gi)"
      >
        {{ t('condition.or') }}
      </EditablePart>
      <span v-if="bracketed(g)">(</span>
      <span v-if="!g.conditions.length">{{ t('condition.none') }}</span>
      <template v-for="(c, i) in g.conditions" :key="i">
        <EditablePart
          v-if="i"
          :editable
          :title="editable ? t('editor.toggleOperator') : undefined"
          @click="split(gi, i)"
        >
          {{ t('condition.and') }}
        </EditablePart>
        <ConditionChip :model-value="c" :editable @remove="remove(gi, i)" />
      </template>
      <EditablePart
        v-if="editable"
        editable
        :title="t('editor.add')"
        @click="g.conditions.push(newCondition())"
      >
        + {{ t('condition.and') }}
      </EditablePart>
      <span v-if="bracketed(g)">)</span>
    </template>
    <EditablePart v-if="editable" editable :title="t('editor.addGroup')" @click="addGroup">
      + {{ t('condition.or') }}
    </EditablePart>
  </div>
</template>
