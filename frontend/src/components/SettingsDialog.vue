<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useQueryClient } from '@tanstack/vue-query'
import Button from 'openvue/button'
import Dialog from 'openvue/dialog'
import InputNumber from 'openvue/inputnumber'
import InputText from 'openvue/inputtext'
import Message from 'openvue/message'
import { useGetConfig, usePutConfig, type Config } from '@/api/generated/api'

const { t } = useI18n()
const visible = defineModel<boolean>('visible', { required: true })

// MR-13: saving PUTs the whole config.
const { refetch } = useGetConfig({ query: { enabled: visible } })
const draft = ref<Config>()
const newRepo = ref('')
// Build the draft from a fresh fetch, not the cache: lists may have changed meanwhile.
watch(
  visible,
  async (open) => {
    draft.value = undefined
    if (!open) return
    const { data } = await refetch()
    if (visible.value && data) draft.value = structuredClone(data)
  },
  { immediate: true },
)

const queryClient = useQueryClient()
const { mutate, error, isPending, reset } = usePutConfig({
  mutation: {
    onSuccess: () => {
      visible.value = false
      return queryClient.invalidateQueries()
    },
  },
})
watch(visible, () => reset())

// MR-17: any URL inside the repo becomes the repo URL. The backend checks the host on save.
const toRepoUrl = (input: string) => {
  try {
    const { origin, pathname } = new URL(input)
    const path = pathname
      .split('/-/', 1)[0]!
      .replace(/\/+$/, '')
      .replace(/\.git$/, '')
    return path.split('/').length > 2 ? origin + path : undefined
  } catch {
    return undefined
  }
}
const invalidUrl = ref(false)
const addRepo = () => {
  const input = newRepo.value.trim()
  if (!input || !draft.value) return
  const repo = toRepoUrl(input)
  invalidUrl.value = !repo
  if (!repo) return
  if (!draft.value.repos.includes(repo)) draft.value.repos.push(repo)
  newRepo.value = ''
}
const save = () => draft.value && mutate({ data: draft.value })
</script>

<template>
  <Dialog v-model:visible="visible" modal :header="t('settings.title')" class="w-full max-w-3xl">
    <form v-if="draft" class="flex flex-col gap-6" @submit.prevent="save">
      <Message v-if="error" severity="error">{{ error.detail ?? error.title }}</Message>

      <section class="flex flex-col gap-2">
        <h3 class="font-semibold">{{ t('settings.repos') }}</h3>
        <div v-for="(repo, i) in draft.repos" :key="repo" class="flex items-center gap-2">
          <span class="grow">{{ repo }}</span>
          <Button
            icon="oi oi-trash"
            severity="secondary"
            text
            :aria-label="t('settings.removeRepo', { repo })"
            @click="draft.repos.splice(i, 1)"
          />
        </div>
        <div class="flex gap-2">
          <InputText
            v-model="newRepo"
            :placeholder="t('settings.repoPlaceholder')"
            :aria-label="t('settings.newRepo')"
            class="grow"
            @keydown.enter.prevent="addRepo"
          />
          <Button
            :label="t('settings.addRepo')"
            icon="oi oi-plus"
            severity="secondary"
            @click="addRepo"
          />
        </div>
        <Message v-if="invalidUrl" severity="error" size="small">{{
          t('settings.invalidUrl')
        }}</Message>
      </section>

      <section class="flex flex-wrap gap-4">
        <label class="flex flex-col gap-1">
          {{ t('settings.pollingInterval') }}
          <InputNumber v-model="draft.pollingIntervalSeconds" :min="1" />
        </label>
        <label class="flex flex-col gap-1">
          {{ t('settings.username') }}
          <InputText v-model="draft.username" />
        </label>
      </section>

      <Button type="submit" :label="t('settings.save')" :loading="isPending" class="self-end" />
    </form>
  </Dialog>
</template>
