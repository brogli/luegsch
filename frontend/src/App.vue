<script setup lang="ts">
import DashboardPage from './components/DashboardPage.vue'
</script>

<template>
  <div class="min-h-screen bg-surface-0 text-surface-900 dark:bg-surface-950 dark:text-surface-0">
    <header class="border-b border-surface-200 dark:border-surface-800">
      <div class="mx-auto flex max-w-7xl items-center justify-between px-6 py-4">
        <span class="text-lg font-semibold">luegsch</span>
        <!-- MR-13: settings button goes here -->
      </div>
    </header>
    <main class="mx-auto max-w-7xl px-6 py-6">
      <DashboardPage />
    </main>
  </div>
</template>
