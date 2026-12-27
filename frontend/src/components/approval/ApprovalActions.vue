<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import { maxDenialMessage } from '../../types/approval/approval'

const props = defineProps<{
  hostName: string
  noAlways: CallFailure | null
  canApprove: boolean
  canDeny: boolean
}>()
const emit = defineEmits<{ approve: []; always: []; deny: [message: string] }>()

const { t } = useI18n()
const textOf = useFailureText()
const message = ref('')
const alwaysText = computed(() =>
  props.noAlways
    ? t('approval.always.unavailable', { reason: textOf(props.noAlways) })
    : t('approval.always.effect', { host: props.hostName }),
)
</script>

<template>
  <div class="answer">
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
    <p>
      {{ alwaysText }}
      <strong v-if="!noAlways">{{ t('approval.always.caution') }}</strong>
    </p>
    <!-- The three places never change: no button turns into another under the pointer. -->
    <div class="actions">
      <button type="button" name="deny-request" :disabled="!canDeny" @click="emit('deny', message)">
        {{ t('approval.deny') }}
      </button>
      <button type="button" name="approve-request" :disabled="!canApprove" @click="emit('approve')">
        {{ t('approval.approve') }}
      </button>
      <button
        v-if="!noAlways"
        type="button"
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
  display: flex;
  flex: none;
  flex-direction: column;
  gap: 8px;
}

label {
  display: flex;
  gap: 8px;
  align-items: center;
  color: var(--text-muted);
}

input {
  flex: 1;
  min-width: 0;
  padding: 5px 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  color: var(--text);
}

p {
  margin: 0;
  color: var(--text-muted);
  overflow-wrap: anywhere;
}

/* A grid that never wraps: the button that lasts stays at the other end. */
.actions {
  display: grid;
  grid-template-columns: auto auto 1fr;
  gap: 10px;
  align-items: start;
}

button {
  padding: 7px 14px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}

button[name='approve-request'] {
  border-color: var(--accent);
}

button[name='always-allow'] {
  justify-self: end;
  margin-left: 48px;
  border-color: var(--danger);
}

button:disabled {
  opacity: 0.6;
}
</style>
