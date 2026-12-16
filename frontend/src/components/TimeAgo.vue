<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIntervalFn, useTimeAgo, type UseTimeAgoMessages } from '@vueuse/core'

const { t } = useI18n()
const unit = (key: string) => (n: number) => t(`time.${key}`, n)
const messages: UseTimeAgoMessages = {
  justNow: t('time.justNow'),
  past: (n: string) => (/\d/.test(n) ? t('time.past', { n }) : n),
  future: (n: string) => (/\d/.test(n) ? t('time.future', { n }) : n),
  second: unit('second'),
  minute: unit('minute'),
  hour: unit('hour'),
  day: unit('day'),
  week: unit('week'),
  month: unit('month'),
  year: unit('year'),
  invalid: '',
}

const props = defineProps<{ time: string }>()
const ago = useTimeAgo(
  computed(() => new Date(props.time)),
  {
    scheduler: (cb) => useIntervalFn(cb, 30_000),
    messages,
  },
)
</script>

<template>
  <time :datetime="time" :title="time">{{ ago }}</time>
</template>
