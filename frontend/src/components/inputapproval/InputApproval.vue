<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { readInputQuestion, typedParts } from '../../composables/inputapproval/inputQuestion'
import type { ApprovalRequest } from '../../types/approval/approval'
import ApprovalText from '../approval/ApprovalText.vue'
import AuditCommand from '../audit/AuditCommand.vue'
import FullScreenInput from './FullScreenInput.vue'
import InputSubmits from './InputSubmits.vue'

const props = defineProps<{ request: ApprovalRequest; shown: boolean }>()
/** Whether the input and the screen were in view, or all of what cannot be read. */
const emit = defineEmits<{ read: [isRead: boolean]; version: [version: number] }>()

const { t } = useI18n()
const question = computed(() => readInputQuestion(props.request.parts))
const typed = computed(() => {
  if (!question.value) return props.request
  const parts = typedParts(question.value, (key) => t(`inputapproval.keys.${key}`))
  return { ...props.request, parts }
})
const screen = computed(() => ({ ...props.request, parts: question.value?.screen ?? [] }))

const isTypedRead = ref(false)
const isScreenRead = ref(false)
watch([isTypedRead, isScreenRead], ([typedRead, screenRead]) =>
  emit('read', typedRead && screenRead),
)
</script>

<template>
  <!-- Every reason to say more about an input is that it can run as root (issue #21). -->
  <p v-if="request.reason" class="warning" data-field="as-root" role="alert">
    {{ t('inputapproval.asRoot') }}
  </p>
  <ApprovalText v-if="!question" :request="request" :shown="shown" @read="emit('read', $event)" />
  <template v-else>
    <p v-if="question.isRepeated" class="warning" data-field="repeated" role="alert">
      {{ t('inputapproval.repeated') }}
    </p>
    <FullScreenInput
      v-if="request.hasScreen"
      :typed="typed"
      :question="question"
      :shown="shown"
      @read="emit('read', $event)"
      @version="emit('version', $event)"
    />
  </template>
  <template v-if="question && !request.hasScreen">
    <p>{{ t('inputapproval.typed') }}</p>
    <div data-input="typed">
      <ApprovalText :request="typed" :shown="shown" @read="isTypedRead = $event" />
    </div>
    <InputSubmits :keys="question.keys" />
    <p class="unread" data-field="unread">
      <strong>{{ t('inputapproval.unread.title') }}</strong> {{ t('inputapproval.unread.detail') }}
    </p>
    <p>{{ t('inputapproval.command') }}</p>
    <AuditCommand data-input="command" :parts="question.command" />
    <p>{{ t('inputapproval.screen') }}</p>
    <div data-input="screen">
      <ApprovalText :request="screen" :shown="shown" @read="isScreenRead = $event" />
    </div>
    <div v-if="question.marked.length" data-input="marked">
      <p>{{ t('inputapproval.marked') }}</p>
      <AuditCommand v-for="(parts, index) in question.marked" :key="index" :parts="parts" />
    </div>
    <p class="warning" data-field="secret">{{ t('inputapproval.secret') }}</p>
  </template>
</template>

<style scoped>
div {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.warning {
  color: var(--danger);
}

/* What the user is most likely to miss: the text can run where nobody judges it. */
.unread {
  padding: 8px;
  border: 1px solid var(--danger);
  border-left-width: 4px;
  border-radius: 6px;
}

.unread strong {
  color: var(--danger);
}
</style>
