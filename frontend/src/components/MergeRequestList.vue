<script setup lang="ts">
import { computed, ref, toRaw } from 'vue'
import { useI18n } from 'vue-i18n'
import { useQueryClient } from '@tanstack/vue-query'
import Badge from 'openvue/badge'
import Button from 'openvue/button'
import InputText from 'openvue/inputtext'
import ProgressSpinner from 'openvue/progressspinner'
import Panel from 'openvue/panel'
import Message from 'openvue/message'
import Column from 'openvue/column'
import DataTable, { type DataTableRowClickEvent } from 'openvue/datatable'
import Tag from 'openvue/tag'
import {
  useGetConfig,
  usePutConfig,
  type List,
  type ListResult,
  type MergeRequest,
} from '@/api/generated/api'
import { describeConditions } from '@/conditionText'
import ConditionEditor from './ConditionEditor.vue'
import TimeAgo from './TimeAgo.vue'

const { t, te } = useI18n()
const props = defineProps<{ list: ListResult; index: number; loading: boolean; isNew?: boolean }>()
const emit = defineEmits<{ done: [] }>()

// MR-15, MR-16: edit one list in place; saving PUTs the whole config with that list replaced.
const { data: config } = useGetConfig()
const draft = ref<List | undefined>(
  props.isNew ? { name: '', groups: [{ conditions: [] }] } : undefined,
)
const queryClient = useQueryClient()
const { mutate, error, isPending, reset } = usePutConfig({
  mutation: {
    onSuccess: async () => {
      await queryClient.invalidateQueries()
      stop()
    },
  },
})

// MR-18
const folded = ref(false)
const foldLabel = computed(() => t(folded.value ? 'list.unfold' : 'list.fold'))

const edit = () => (draft.value = structuredClone(toRaw(config.value!.lists[props.index])))
const stop = () => {
  draft.value = undefined
  reset()
  emit('done')
}
const put = (lists: List[]) => mutate({ data: { ...config.value!, lists } })
const save = () => {
  const lists = [...config.value!.lists]
  if (props.isNew) lists.push(draft.value!)
  else lists[props.index] = draft.value!
  put(lists)
}
const remove = () => {
  if (props.isNew) return stop()
  if (confirm(t('list.confirmRemove', { name: props.list.name })))
    put(config.value!.lists.filter((_, i) => i !== props.index))
}

const pipelineSeverity: Record<string, string> = {
  success: 'success',
  failed: 'danger',
  running: 'info',
  pending: 'warn',
}

const open = (e: DataTableRowClickEvent<MergeRequest>) =>
  window.open(e.data.webUrl, '_blank', 'noopener')
</script>

<template>
  <Panel
    v-model:collapsed="folded"
    toggleable
    :toggle-button-props="{
      ariaLabel: foldLabel,
      severity: 'secondary',
      text: true,
      rounded: true,
    }"
    :pt="{ contentWrapper: { class: 'min-w-0' }, content: { class: '!p-0' } }"
  >
    <template #header>
      <div v-if="draft" class="flex flex-1 flex-col gap-2">
        <Message v-if="error" severity="error">{{ error.detail ?? error.title }}</Message>
        <InputText
          v-model="draft.name"
          :placeholder="t('list.name')"
          :aria-label="t('list.name')"
        />
        <ConditionEditor v-model="draft.groups" />
        <div class="flex gap-2">
          <Button :label="t('list.save')" :loading="isPending" @click="save" />
          <Button :label="t('list.cancel')" severity="secondary" @click="stop" />
          <Button
            :label="t('list.remove')"
            severity="danger"
            text
            class="ml-auto"
            @click="remove"
          />
        </div>
      </div>
      <div v-else class="flex flex-1 items-start gap-2">
        <div>
          <h2 class="flex items-center gap-2 text-lg font-semibold">
            {{ list.name }}
            <Badge :value="list.mergeRequests.length" severity="secondary" />
            <ProgressSpinner v-if="loading" class="!m-0 !size-4" :aria-label="t('list.loading')" />
          </h2>
          <p class="text-sm font-normal text-surface-500">
            {{ describeConditions(config?.lists[index]?.groups ?? [], t) }}
          </p>
        </div>
        <Button
          icon="oi oi-pencil"
          severity="secondary"
          text
          :aria-label="t('list.edit')"
          :disabled="!config"
          @click="edit"
        />
      </div>
    </template>
    <!-- rows arrive sorted (MR-5); no sortable columns -->
    <DataTable :value="list.mergeRequests" data-key="webUrl" row-hover @row-click="open">
      <template #empty>{{ t('list.empty') }}</template>
      <Column :header="t('columns.title')">
        <template #body="{ data }">
          <a :href="data.webUrl" target="_blank" rel="noopener" class="hover:underline" @click.stop>
            {{ data.title }}
          </a>
          <Tag v-if="data.draft" :value="t('list.draft')" severity="secondary" class="ml-2" />
        </template>
      </Column>
      <Column field="repo" :header="t('columns.repo')" />
      <Column field="author" :header="t('columns.author')" />
      <Column :header="t('columns.reviewers')">
        <template #body="{ data }">{{ data.reviewers.join(', ') }}</template>
      </Column>
      <Column field="approvals" :header="t('columns.approvals')" />
      <Column field="unresolvedThreads" :header="t('columns.unresolvedThreads')" />
      <Column :header="t('columns.pipeline')">
        <template #body="{ data }">
          <Tag
            v-if="data.pipelineStatus"
            :value="
              te(`pipeline.${data.pipelineStatus}`)
                ? t(`pipeline.${data.pipelineStatus}`)
                : t('pipeline.unknown')
            "
            :severity="pipelineSeverity[data.pipelineStatus] ?? 'secondary'"
          />
        </template>
      </Column>
      <Column :header="t('columns.updated')">
        <template #body="{ data }">
          <TimeAgo :time="data.updatedAt" />
        </template>
      </Column>
    </DataTable>
  </Panel>
</template>
