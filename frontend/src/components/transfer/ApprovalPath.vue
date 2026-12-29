<script setup lang="ts">
import { computed } from 'vue'
import type { ApprovalPart, ApprovalRequest } from '../../types/approval/approval'
import ApprovalText from '../approval/ApprovalText.vue'

/** One path of a request, with what it is for. */
const props = defineProps<{
  request: ApprovalRequest
  parts: ApprovalPart[]
  field: string
  label: string
  shown: boolean
}>()
const emit = defineEmits<{ read: [isRead: boolean] }>()

const path = computed(() => ({ ...props.request, parts: props.parts }))
</script>

<template>
  <section class="path">
    <p>{{ label }}</p>
    <div :data-path="field">
      <ApprovalText :request="path" :shown="shown" @read="emit('read', $event)" />
    </div>
  </section>
</template>

<style scoped>
/* Low enough for the answers to fit below it in a small window: how long a path
   is stands beside its label. */
.path {
  position: relative;
  display: grid;
  flex: none;
  gap: 4px;
  align-content: start;
}

[data-path] {
  display: grid;
  gap: 4px;
}

[data-path] :deep(pre) {
  padding-block: 7px;
  font-size: 14px;
}

[data-path] :deep(.size) {
  position: absolute;
  top: 0;
  right: 0;
}
</style>
