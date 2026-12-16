<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Message from 'openvue/message'
import ProgressSpinner from 'openvue/progressspinner'
import { useGetConfig, useGetDashboard } from '@/api/generated/api'
import Button from 'openvue/button'
import MergeRequestList from './MergeRequestList.vue'
import TimeAgo from './TimeAgo.vue'

const { t } = useI18n()
defineEmits<{ openSettings: [] }>()

const { data, error } = useGetDashboard({ query: { refetchInterval: 5000 } }) // REF-1

const { data: config } = useGetConfig()

const adding = ref(false)
const repos = computed(() => data.value?.repos ?? [])
// The config owns list identity; rows are only valid while the dashboard has the same lists.
const inSync = computed(() => data.value?.lists.length === config.value?.lists.length)
const allReposPolled = computed(() => repos.value.every((r) => r.lastUpdated || r.error))
</script>

<template>
  <div class="flex flex-col gap-6">
    <Message v-if="error" severity="error">{{
      t('dashboard.backendFailed', { title: error.title })
    }}</Message>
    <Message v-if="data?.glabError" severity="error">{{
      t('dashboard.glabError', { error: data.glabError })
    }}</Message>
    <Message v-for="repo in repos.filter((r) => r.error)" :key="repo.name" severity="error">
      {{ t('dashboard.pollFailed', { repo: repo.name, error: repo.error }) }}
    </Message>

    <ProgressSpinner v-if="!data && !error" />
    <template v-else-if="data">
      <Message v-if="!repos.length" severity="info">
        {{ t('dashboard.noRepos') }}
        <Button
          :label="t('dashboard.addRepoInSettings')"
          variant="link"
          @click="$emit('openSettings')"
        />
      </Message>
      <ul v-else class="flex flex-wrap gap-x-6 gap-y-1 text-sm text-surface-500">
        <li v-for="repo in repos" :key="repo.name">
          {{ repo.name }}:
          <TimeAgo v-if="repo.lastUpdated" :time="repo.lastUpdated" />
          <template v-else>{{ t('dashboard.notPolled') }}</template>
        </li>
      </ul>

      <MergeRequestList
        v-for="(list, i) in config?.lists"
        :key="list.name"
        :list="{ name: list.name, mergeRequests: inSync ? data.lists[i]!.mergeRequests : [] }"
        :index="i"
        :loading="!allReposPolled || !inSync"
      />
      <MergeRequestList
        v-if="adding && config"
        :list="{ name: '', mergeRequests: [] }"
        :index="config?.lists.length ?? 0"
        is-new
        :loading="false"
        @done="adding = false"
      />
      <Button
        v-if="!adding"
        :label="t('dashboard.addList')"
        icon="oi oi-plus"
        severity="secondary"
        class="self-start"
        @click="adding = true"
      />
    </template>
  </div>
</template>
