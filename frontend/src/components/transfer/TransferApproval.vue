<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { readTransferQuestion } from '../../composables/transfer/transferQuestion'
import type { ApprovalRequest } from '../../types/approval/approval'
import ApprovalText from '../approval/ApprovalText.vue'

const props = defineProps<{ request: ApprovalRequest; shown: boolean }>()
/** Whether every path was in view, or all of a request that cannot be read. */
const emit = defineEmits<{ read: [isRead: boolean] }>()

const { t } = useI18n()
const question = computed(() => readTransferQuestion(props.request.parts))
const paths = computed(() => {
  if (!question.value) return []
  const { direction, from, to, askedRemote } = question.value
  const shownPaths = [
    { field: 'from', label: `transfer.${direction}.from`, parts: from },
    { field: 'to', label: `transfer.${direction}.to`, parts: to },
    { field: 'askedRemote', label: 'transfer.askedRemote', parts: askedRemote },
  ]
  return shownPaths
    .filter(({ parts }) => parts.length > 0)
    .map(({ field, label, parts }) => ({ field, label, request: { ...props.request, parts } }))
})
const readFields = ref<Record<string, boolean>>({})
const onPathRead = (field: string, isRead: boolean): void => {
  readFields.value = { ...readFields.value, [field]: isRead }
}
watch(readFields, (read) => emit('read', paths.value.every((path) => read[path.field])))
</script>

<template>
  <ApprovalText v-if="!question" :request="request" :shown="shown" @read="emit('read', $event)" />
  <template v-else>
    <p data-field="direction">
      {{ t(`transfer.direction.${question.direction}`, { host: question.hostName }) }}
    </p>
    <section v-for="path in paths" :key="path.field" class="path">
      <p>{{ t(path.label) }}</p>
      <div :data-path="path.field">
        <ApprovalText :request="path.request" :shown="shown" @read="onPathRead(path.field, $event)" />
      </div>
    </section>
    <div class="outcome">
      <p data-field="destination" :class="{ overwrites: question.overwrites }">
        {{ t(question.overwrites ? 'transfer.overwrites' : 'transfer.newFile') }}
      </p>
      <p data-field="size">{{ t('transfer.size', { bytes: question.size.toLocaleString() }) }}</p>
    </div>
    <p data-field="host-limit" class="limit">{{ t('transfer.hostLimit') }}</p>
  </template>
</template>

<style scoped>
/* Low enough for the answers to fit below it in a small window: how long a path
   is stands beside its label. */
.path {
  position: relative;
  display: grid;
  flex: none;
  gap: 4px;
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

.outcome {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 16px;
}

.limit {
  color: var(--text-muted);
  font-size: 12px;
}

.overwrites {
  color: var(--danger);
  font-weight: bold;
}
</style>
