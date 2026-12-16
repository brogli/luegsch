<script setup lang="ts">
import { formatTimeAgo } from '@vueuse/core'
import Badge from 'openvue/badge'
import Column from 'openvue/column'
import DataTable, { type DataTableRowClickEvent } from 'openvue/datatable'
import Tag from 'openvue/tag'
import type { ListResult, MergeRequest } from '@/api/generated/api'

defineProps<{ list: ListResult; loading: boolean; now: Date }>()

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
  <!-- rows arrive sorted (MR-5); no sortable columns -->
  <DataTable :value="list.mergeRequests" :loading data-key="webUrl" row-hover @row-click="open">
    <template #header>
      <h2 class="flex items-center gap-2 text-lg font-semibold">
        {{ list.name }}
        <Badge :value="list.mergeRequests.length" severity="secondary" />
      </h2>
    </template>
    <template #empty>No merge requests.</template>
    <Column header="Title">
      <template #body="{ data }">
        <a :href="data.webUrl" target="_blank" rel="noopener" class="hover:underline" @click.stop>
          {{ data.title }}
        </a>
        <Tag v-if="data.draft" value="draft" severity="secondary" class="ml-2" />
      </template>
    </Column>
    <Column field="repo" header="Repo" />
    <Column field="author" header="Author" />
    <Column header="Reviewers">
      <template #body="{ data }">{{ data.reviewers.join(', ') }}</template>
    </Column>
    <Column field="approvals" header="Approvals" />
    <Column field="unresolvedThreads" header="Unresolved threads" />
    <Column header="Pipeline">
      <template #body="{ data }">
        <Tag
          v-if="data.pipelineStatus"
          :value="data.pipelineStatus"
          :severity="pipelineSeverity[data.pipelineStatus] ?? 'secondary'"
        />
      </template>
    </Column>
    <Column header="Updated">
      <template #body="{ data }">
        <time :datetime="data.updatedAt" :title="data.updatedAt">
          {{ formatTimeAgo(new Date(data.updatedAt), {}, now) }}
        </time>
      </template>
    </Column>
  </DataTable>
</template>
