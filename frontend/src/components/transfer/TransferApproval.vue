<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRequestedChanges } from '../../composables/approval/useRequestedChanges'
import { readTransferQuestion } from '../../composables/transfer/transferQuestion'
import { useFailureText } from '../../composables/useFailureText'
import type { ApprovalRequest } from '../../types/approval/approval'
import ApprovalText from '../approval/ApprovalText.vue'
import RequestedChanges from '../approval/RequestedChanges.vue'
import ApprovalPath from './ApprovalPath.vue'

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
  return shownPaths.filter(({ parts }) => parts.length > 0)
})
const { comparison, failure } = useRequestedChanges(() => props.request)
const textOf = useFailureText()
/** Until the changes arrive the user has not seen what they approve. */
const isAnswered = computed(
  () => !props.request.hasChanges || !!comparison.value || !!failure.value,
)
const readFields = ref<Record<string, boolean>>({})
const onPathRead = (field: string, isRead: boolean): void => {
  readFields.value = { ...readFields.value, [field]: isRead }
}
watch([readFields, isAnswered], ([read, isKnown]) =>
  emit('read', isKnown && paths.value.every((path) => read[path.field])),
)
</script>

<template>
  <ApprovalText v-if="!question" :request="request" :shown="shown" @read="emit('read', $event)" />
  <template v-else>
    <p data-field="direction">
      {{ t(`transfer.direction.${question.direction}`, { host: question.hostName }) }}
    </p>
    <div class="paths">
      <ApprovalPath
        v-for="path in paths"
        :key="path.field"
        :request="request"
        :parts="path.parts"
        :field="path.field"
        :label="t(path.label)"
        :shown="shown"
        @read="onPathRead(path.field, $event)"
      />
    </div>
    <div class="outcome">
      <p data-field="destination" :class="{ overwrites: question.overwrites }">
        {{ t(question.overwrites ? 'transfer.overwrites' : 'transfer.newFile') }}
      </p>
      <p data-field="size">{{ t('transfer.size', { bytes: question.size.toLocaleString() }) }}</p>
    </div>
    <RequestedChanges v-if="comparison" :key="request.id" :comparison="comparison" :shown="shown" />
    <p v-if="failure" class="failure" role="alert">{{ textOf(failure) }}</p>
    <p data-field="host-limit" class="limit">{{ t('transfer.hostLimit') }}</p>
  </template>
</template>

<style scoped>
/* Side by side where there is room for it. */
.paths {
  display: grid;
  flex: none;
  grid-template-columns: repeat(auto-fit, minmax(min(340px, 100%), 1fr));
  gap: 12px 16px;
}

.outcome {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 4px 16px;
}

.limit {
  flex: none;
  color: var(--text-muted);
  font-size: 12px;
}

.overwrites {
  color: var(--danger);
  font-weight: bold;
}
</style>
