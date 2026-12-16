<script setup lang="ts">
import { computed } from 'vue'
import { useIntervalFn, useTimeAgo } from '@vueuse/core'

const props = defineProps<{ time: string }>()
const ago = useTimeAgo(
  computed(() => new Date(props.time)),
  { scheduler: (cb) => useIntervalFn(cb, 30_000) },
)
</script>

<template>
  <time :datetime="time" :title="time">{{ ago }}</time>
</template>
