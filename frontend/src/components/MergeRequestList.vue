<script setup lang="ts">
import { computed, ref, toRaw } from 'vue'
import { useI18n } from 'vue-i18n'
import { useQueryClient } from '@tanstack/vue-query'
import Badge from 'openvue/badge'
import Button from 'openvue/button'
import ProgressSpinner from 'openvue/progressspinner'
import Panel from 'openvue/panel'
import Message from 'openvue/message'
import Column from 'openvue/column'
import DataTable, { type DataTableRowClickEvent } from 'openvue/datatable'
import Tag from 'openvue/tag'
import { useGetConfig, usePutConfig, type List, type MergeRequest } from '@/api/generated/api'
import ConditionChips from './ConditionChips.vue'
import TimeAgo from './TimeAgo.vue'

const { t, te } = useI18n()
// name and mergeRequests are separate props: one object prop would be new on every render of the
// dashboard and re-render the whole table each time the status line changes.
const props = defineProps<{
  name: string
  mergeRequests: MergeRequest[]
  index: number
  loading: boolean
  isNew?: boolean
}>()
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
  if (confirm(t('list.confirmRemove', { name: props.name })))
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
      <!-- MR-15, MR-21: edit mode keeps the header's layout; name and conditions become editable in place. -->
      <div class="flex flex-1 items-start gap-2">
        <div class="min-w-0">
          <h2 class="flex items-center gap-2 text-lg font-semibold">
            <input
              v-if="draft"
              v-model="draft.name"
              :placeholder="t('list.name')"
              :aria-label="t('list.name')"
              :size="draft.name.length || t('list.name').length"
              class="field-sizing-content border-b border-dashed border-surface-400 outline-none focus:border-primary"
            />
            <span v-else class="border-b border-transparent">{{ name }}</span>
            <Badge :value="mergeRequests.length" severity="secondary" />
            <ProgressSpinner v-if="loading" class="!m-0 !size-4" :aria-label="t('list.loading')" />
          </h2>
          <ConditionChips
            :model-value="draft?.groups ?? config?.lists[index]?.groups ?? []"
            :editable="!!draft"
          />
          <Message v-if="error" severity="error" class="mt-2">
            {{ error.detail ?? error.title }}
          </Message>
        </div>
        <template v-if="draft">
          <Button :label="t('list.save')" :loading="isPending" size="small" @click="save" />
          <Button :label="t('list.cancel')" severity="secondary" size="small" @click="stop" />
          <Button :label="t('list.remove')" severity="danger" text size="small" @click="remove" />
        </template>
        <Button
          v-else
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
    <DataTable :value="mergeRequests" data-key="webUrl" row-hover @row-click="open">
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
