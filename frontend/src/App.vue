<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Button from 'openvue/button'
import DashboardPage from './components/DashboardPage.vue'
import SettingsDialog from './components/SettingsDialog.vue'

const { t } = useI18n()
const settingsOpen = ref(false)
</script>

<template>
  <div class="min-h-screen bg-surface-0 text-surface-900 dark:bg-surface-950 dark:text-surface-0">
    <header class="border-b border-surface-200 dark:border-surface-800">
      <div class="mx-auto flex max-w-7xl items-center justify-between px-6 py-4">
        <span class="text-lg font-semibold">luegsch</span>
        <Button
          icon="oi oi-cog"
          severity="secondary"
          text
          :aria-label="t('app.settings')"
          @click="settingsOpen = true"
        />
      </div>
    </header>
    <main class="mx-auto max-w-7xl px-6 py-6">
      <DashboardPage @open-settings="settingsOpen = true" />
      <SettingsDialog v-model:visible="settingsOpen" />
    </main>
  </div>
</template>
