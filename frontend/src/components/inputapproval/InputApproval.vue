<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { readInputQuestion, typedParts } from '../../composables/inputapproval/inputQuestion'
import type { ApprovalRequest } from '../../types/approval/approval'
import ApprovalText from '../approval/ApprovalText.vue'
import AuditCommand from '../audit/AuditCommand.vue'

const props = defineProps<{ request: ApprovalRequest; shown: boolean }>()
/** Whether the input and the screen were in view, or all of what cannot be read. */
const emit = defineEmits<{ read: [isRead: boolean] }>()

const { t } = useI18n()
const question = computed(() => readInputQuestion(props.request.parts))
const typed = computed(() => {
  if (!question.value) return props.request
  const parts = typedParts(question.value, (key) => t(`inputapproval.keys.${key}`))
  return { ...props.request, parts }
})
const screen = computed(() => ({ ...props.request, parts: question.value?.screen ?? [] }))
const enters = computed(() => question.value?.keys.filter((key) => key === 'enter').length ?? 0)

const isTypedRead = ref(false)
const isScreenRead = ref(false)
watch([isTypedRead, isScreenRead], ([typedRead, screenRead]) =>
  emit('read', typedRead && screenRead),
)
</script>

<template>
  <ApprovalText v-if="!question" :request="request" :shown="shown" @read="emit('read', $event)" />
  <template v-else>
    <p v-if="question.isRepeated" class="warning" data-field="repeated" role="alert">
      {{ t('inputapproval.repeated') }}
    </p>
    <p>{{ t('inputapproval.typed') }}</p>
    <div data-input="typed">
      <ApprovalText :request="typed" :shown="shown" @read="isTypedRead = $event" />
    </div>
    <p data-field="enters" :class="{ warning: enters > 1 }">
      {{ t('inputapproval.enters', { count: enters }, enters) }}
    </p>
    <p>{{ t('inputapproval.command') }}</p>
    <AuditCommand data-input="command" :parts="question.command" />
    <p>{{ t('inputapproval.screen') }}</p>
    <div data-input="screen">
      <ApprovalText :request="screen" :shown="shown" @read="isScreenRead = $event" />
    </div>
    <p class="warning" data-field="secret">{{ t('inputapproval.secret') }}</p>
    <p data-field="unread">{{ t('inputapproval.unread') }}</p>
  </template>
</template>

<style scoped>
p {
  margin: 0;
}

div {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.warning {
  color: var(--danger);
}
</style>
