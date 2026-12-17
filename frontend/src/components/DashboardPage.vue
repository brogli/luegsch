<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Message from 'openvue/message'
import ProgressSpinner from 'openvue/progressspinner'
import { useGetConfig, type MergeRequest } from '@/api/generated/api'
import { useDashboard } from '@/api/useDashboard'
import Button from 'openvue/button'
import Panel from 'openvue/panel'
import MergeRequestList from './MergeRequestList.vue'
import TimeAgo from './TimeAgo.vue'

const { t } = useI18n()
defineEmits<{ openSettings: [] }>()

const { data, error } = useDashboard()

const { data: config } = useGetConfig()

const adding = ref(false)
// One shared array: a new one per render would re-render every list.
const noMergeRequests: MergeRequest[] = []
const repos = computed(() => data.value?.repos ?? [])
// The config owns list identity; rows are only valid while the dashboard has the same lists.
const inSync = computed(() => data.value?.lists.length === config.value?.lists.length)
const statusText = computed(() => {
  const status = data.value?.status
  if (!status) return t('dashboard.idle')
  return t(`dashboard.${status.kind}`, { repo: status.repo })
})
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
    <Message v-if="data?.discoveryError" severity="error">{{
      t('dashboard.discoveryError', { error: data.discoveryError })
    }}</Message>
    <Message v-for="repo in repos.filter((r) => r.error)" :key="repo.name" severity="error">
      {{ t('dashboard.pollFailed', { repo: repo.name, error: repo.error }) }}
    </Message>

    <ProgressSpinner v-if="!data && !error" />
    <template v-else-if="data">
      <Message v-if="!repos.length && data.status?.kind !== 'discovering'" severity="info">
        {{ t('dashboard.noRepos') }}
        <Button
          :label="t('dashboard.addRepoInSettings')"
          variant="link"
          @click="$emit('openSettings')"
        />
      </Message>
      <Panel
        toggleable
        collapsed
        class="text-sm"
        :toggle-button-props="{
          ariaLabel: t('dashboard.toggleRepos'),
          severity: 'secondary',
          text: true,
          rounded: true,
        }"
      >
        <template #header>
          <span>
            {{ statusText }}
            <TimeAgo v-if="data.status?.kind === 'polled'" :time="data.status.at" />
          </span>
        </template>
        <ul class="flex flex-col gap-1">
          <li v-for="repo in repos" :key="repo.name">
            {{ repo.name }} ({{ t(`dashboard.${repo.source}`) }}):
            <TimeAgo v-if="repo.lastUpdated" :time="repo.lastUpdated" />
            <template v-else>{{ t('dashboard.notPolled') }}</template>
          </li>
        </ul>
      </Panel>

      <MergeRequestList
        v-for="(list, i) in config?.lists"
        :key="list.name"
        :name="list.name"
        :merge-requests="inSync ? data.lists[i]!.mergeRequests : noMergeRequests"
        :index="i"
        :loading="!allReposPolled || !inSync"
      />
      <MergeRequestList
        v-if="adding && config"
        name=""
        :merge-requests="noMergeRequests"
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
    <footer v-if="data" class="text-sm text-surface-500">
      {{ t('dashboard.version', { version: data.version }) }}
    </footer>
  </div>
</template>
