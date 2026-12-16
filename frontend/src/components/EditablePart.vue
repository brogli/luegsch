<script setup lang="ts">
// MR-21: one box whether shown or edited; editing only adds hover and a dotted underline.
defineProps<{ editable?: boolean }>()
const emit = defineEmits<{ click: [event: MouseEvent] }>()
</script>

<template>
  <button
    v-if="editable"
    type="button"
    class="cursor-pointer rounded px-0.5 underline decoration-dotted underline-offset-4 hover:bg-surface-200 dark:hover:bg-surface-700"
    @click="emit('click', $event)"
  >
    <slot />
  </button>
  <span v-else class="rounded px-0.5"><slot /></span>
</template>
