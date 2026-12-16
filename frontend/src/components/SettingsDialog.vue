<script setup lang="ts">
import { ref, toRaw, watch } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import Button from 'openvue/button'
import Dialog from 'openvue/dialog'
import InputNumber from 'openvue/inputnumber'
import InputText from 'openvue/inputtext'
import Message from 'openvue/message'
import { useGetConfig, usePutConfig, type Config } from '@/api/generated/api'
import ConditionEditor from './ConditionEditor.vue'

const visible = defineModel<boolean>('visible', { required: true })

// MR-13 settings and MR-10 lists share one draft; saving PUTs the whole config.
const { data } = useGetConfig({ query: { enabled: visible } })
const draft = ref<Config>()
const newRepo = ref('')
watch(
  () => (visible.value ? data.value : undefined),
  (config) => (draft.value = config && structuredClone(toRaw(config))),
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

const addRepo = () => {
  const repo = newRepo.value.trim()
  if (repo && draft.value && !draft.value.repos.includes(repo)) draft.value.repos.push(repo)
  newRepo.value = ''
}
const save = () => draft.value && mutate({ data: draft.value })
</script>

<template>
  <Dialog v-model:visible="visible" modal header="Settings" class="w-full max-w-3xl">
    <form v-if="draft" class="flex flex-col gap-6" @submit.prevent="save">
      <Message v-if="error" severity="error">{{ error.detail ?? error.title }}</Message>

      <section class="flex flex-col gap-2">
        <h3 class="font-semibold">Repos</h3>
        <div v-for="(repo, i) in draft.repos" :key="repo" class="flex items-center gap-2">
          <span class="grow">{{ repo }}</span>
          <Button
            icon="oi oi-trash"
            severity="secondary"
            text
            :aria-label="`Remove ${repo}`"
            @click="draft.repos.splice(i, 1)"
          />
        </div>
        <div class="flex gap-2">
          <InputText
            v-model="newRepo"
            placeholder="group/project"
            aria-label="New repo"
            class="grow"
            @keydown.enter.prevent="addRepo"
          />
          <Button label="Add repo" icon="oi oi-plus" severity="secondary" @click="addRepo" />
        </div>
      </section>

      <section class="flex flex-wrap gap-4">
        <label class="flex flex-col gap-1">
          Polling interval (seconds)
          <InputNumber v-model="draft.pollingIntervalSeconds" :min="1" />
        </label>
        <label class="flex flex-col gap-1">
          Username (empty = glab user)
          <InputText v-model="draft.username" />
        </label>
      </section>

      <section class="flex flex-col gap-4">
        <h3 class="font-semibold">Lists</h3>
        <div
          v-for="(list, i) in draft.lists"
          :key="i"
          data-test="list"
          class="flex flex-col gap-2 rounded border border-surface-200 p-3 dark:border-surface-700"
        >
          <div class="flex gap-2">
            <InputText
              v-model="list.name"
              placeholder="List name"
              aria-label="List name"
              class="grow"
            />
            <Button
              icon="oi oi-trash"
              severity="secondary"
              text
              aria-label="Remove list"
              @click="draft.lists.splice(i, 1)"
            />
          </div>
          <ConditionEditor v-model="list.conditions" />
        </div>
        <Button
          label="Add list"
          icon="oi oi-plus"
          severity="secondary"
          class="self-start"
          @click="draft.lists.push({ name: '', conditions: [] })"
        />
      </section>

      <Button type="submit" label="Save" :loading="isPending" class="self-end" />
    </form>
  </Dialog>
</template>
