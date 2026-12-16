<script setup lang="ts">
import { computed } from 'vue'
import { formatTimeAgo, useIntervalFn, useNow } from '@vueuse/core'
import Message from 'openvue/message'
import ProgressSpinner from 'openvue/progressspinner'
import { useGetDashboard } from '@/api/generated/api'
import Button from 'openvue/button'
import MergeRequestList from './MergeRequestList.vue'

defineEmits<{ openSettings: [] }>()

const { data, error } = useGetDashboard({ query: { refetchInterval: 5000 } }) // REF-1
const now = useNow({ scheduler: (cb) => useIntervalFn(cb, 30_000) })

const repos = computed(() => data.value?.repos ?? [])
const allReposPolled = computed(() => repos.value.every((r) => r.lastUpdated || r.error))
</script>

<template>
  <div class="flex flex-col gap-6">
    <Message v-if="error" severity="error">Backend request failed: {{ error.title }}</Message>
    <Message v-if="data?.glabError" severity="error">glab: {{ data.glabError }}</Message>
    <Message v-for="repo in repos.filter((r) => r.error)" :key="repo.name" severity="error">
      Polling {{ repo.name }} failed: {{ repo.error }}
    </Message>

    <ProgressSpinner v-if="!data && !error" />
    <template v-else-if="data">
      <Message v-if="!repos.length" severity="info">
        No repo configured.
        <Button label="Add one in the settings" variant="link" @click="$emit('openSettings')" />
      </Message>
      <ul v-else class="flex flex-wrap gap-x-6 gap-y-1 text-sm text-surface-500">
        <li v-for="repo in repos" :key="repo.name">
          {{ repo.name }}:
          <time v-if="repo.lastUpdated" :datetime="repo.lastUpdated" :title="repo.lastUpdated">
            {{ formatTimeAgo(new Date(repo.lastUpdated), {}, now) }}
          </time>
          <template v-else>not polled yet</template>
        </li>
      </ul>

      <MergeRequestList
        v-for="list in data.lists"
        :key="list.name"
        :list="list"
        :loading="!allReposPolled"
        :now="now"
      />
    </template>
  </div>
</template>
