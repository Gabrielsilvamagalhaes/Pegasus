<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTerminalControl } from '../../composables/takeover/useTerminalControl'
import { requestText } from '../../services/approval/requestText'
import { injectRequired } from '../../services/injectRequired'
import { takeoverServiceKey } from '../../services/takeover/takeoverService'
import type { ApprovalRequest } from '../../types/approval/approval'

/** Leads to a request. It is answered below its terminal and nowhere else. */
const props = defineProps<{ request: ApprovalRequest; canShow: boolean }>()
const emit = defineEmits<{ show: [] }>()

const { t } = useI18n()
const text = computed(() => requestText(props.request))
const control = useTerminalControl(injectRequired(takeoverServiceKey), props.request.sessionId)
/** The same words as below the terminal, where the approval is. */
const returnText = computed(() => {
  if (!props.request.returnsTerminal) return ''
  const { blocked } = control.value
  return t(blocked ? `takeover.blocked.${blocked}` : 'takeover.approval')
})
</script>

<template>
  <section>
    <h3>{{ t(request.isApproved ? 'approval.onceFree.title' : 'chat.approval.title') }}</h3>
    <p v-if="request.database">{{ t('chat.approval.query', { name: request.database.name }) }}</p>
    <p class="command">{{ text }}</p>
    <p v-if="request.isApproved">{{ t('approval.onceFree.approved') }}</p>
    <p v-if="returnText">{{ returnText }}</p>
    <button v-if="canShow" type="button" name="show-request" @click="emit('show')">
      {{ t('chat.approval.show') }}
    </button>
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 8px;
  justify-items: start;
  padding: 10px;
  border: 1px solid var(--agent);
  border-radius: 9px;
  background: var(--surface-approval);
}

h3 {
  margin: 0;
  font: 600 13px / 1.4 var(--font-ui);
}

p:not(.command) {
  color: var(--text-approval);
  font-size: 12px;
}

/* All of it is below the terminal, where it can be approved. */
.command {
  display: -webkit-box;
  overflow: hidden;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 4;
  font: 400 12px / 1.5 var(--font-terminal);
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

button {
  min-height: 30px;
}
</style>
