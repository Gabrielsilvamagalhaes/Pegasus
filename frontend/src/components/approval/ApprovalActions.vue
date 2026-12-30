<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CallFailure } from '../../services/callFailure'
import { maxDenialMessage } from '../../types/approval/approval'
import AlwaysAllowNote from './AlwaysAllowNote.vue'

defineProps<{
  hostName: string
  noAlways: CallFailure | null
  canApprove: boolean
  canDeny: boolean
  /** Whether it is approved already, so that only a denial is left to give. */
  approved: boolean
  /** Whether the same command can do something else later. */
  mayVary: boolean
  /** One row, for a request that needs the room and that no answer is kept for. */
  compact: boolean
}>()
const emit = defineEmits<{ approve: []; always: []; deny: [message: string] }>()

const { t } = useI18n()
const message = ref('')
</script>

<template>
  <div class="answer" :class="{ compact }">
    <!-- No form around it: Enter in the message answers nothing. -->
    <label>
      {{ t('approval.message') }}
      <input
        v-model="message"
        type="text"
        name="denial-message"
        autocomplete="off"
        :maxlength="maxDenialMessage"
      />
    </label>
    <AlwaysAllowNote
      v-if="!compact && !approved"
      class="note"
      :host-name="hostName"
      :no-always="noAlways"
      :may-vary="mayVary"
    />
    <!-- The three places never change: no button turns into another under the pointer. -->
    <div class="actions">
      <button type="button" name="deny-request" :disabled="!canDeny" @click="emit('deny', message)">
        {{ t('approval.deny') }}
      </button>
      <button
        v-if="!approved"
        type="button"
        name="approve-request"
        :disabled="!canApprove"
        @click="emit('approve')"
      >
        {{ t('approval.approve') }}
      </button>
      <button
        v-if="!noAlways && !approved"
        type="button"
        class="danger"
        name="always-allow"
        :disabled="!canApprove"
        @click="emit('always')"
      >
        {{ t('approval.always.allow') }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.answer {
  display: grid;
  flex: none;
  grid-template-columns: minmax(0, 400px) minmax(0, 330px);
  gap: 14px 24px;
  justify-content: space-between;
}

label {
  display: grid;
  gap: 6px;
  align-content: start;
  color: var(--text-muted);
}

input {
  min-height: 32px;
}

/* A grid that never wraps: the button that lasts stays at the other end. */
.actions {
  display: grid;
  grid-column: 1 / -1;
  grid-template-columns: auto auto 1fr;
  gap: 10px;
  align-items: start;
}

button[name='deny-request'] {
  background: var(--surface);
}

button[name='approve-request'] {
  border-color: var(--text);
  background: var(--text);
  color: var(--text-on-color);
}

button[name='always-allow'] {
  justify-self: end;
  margin-left: 48px;
}

.compact {
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: end;
}

.compact .actions {
  grid-column: auto;
}

@media (max-width: 760px) {
  .answer {
    grid-template-columns: minmax(0, 1fr);
    gap: 10px;
  }
}

@media (max-height: 460px) {
  label {
    grid-template-columns: auto 1fr;
    align-items: center;
  }
}
</style>
