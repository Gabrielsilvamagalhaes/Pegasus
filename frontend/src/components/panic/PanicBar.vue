<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePanic } from '../../composables/panic/usePanic'
import { useFailureText } from '../../composables/useFailureText'
import type { PanicService } from '../../services/panic/panicService'
import PanicQuestion from './PanicQuestion.vue'

const props = defineProps<{ service: PanicService }>()

const { t } = useI18n()
const textOf = useFailureText()
const panic = usePanic(props.service)
const { status, offering, interrupted, failure } = panic
const confirming = ref(false)

const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const interruptedText = computed(() =>
  interrupted.value === null
    ? ''
    : t('panic.interrupted', { count: interrupted.value }, interrupted.value),
)

function onStopClick(): void {
  confirming.value = false
  void panic.press()
}

function onAllowConfirm(): void {
  confirming.value = false
  void panic.unblock()
}
</script>

<template>
  <section class="panic" :class="{ blocked: status.blocked }">
    <!-- Everything clickable that opens a question is here, at the right end. Keys
         keep the buttons apart: a focused one never turns into another. -->
    <div class="actions" data-row="actions">
      <button
        v-if="!status.blocked"
        key="stop"
        type="button"
        name="panic-stop"
        class="stop"
        @mousedown.prevent
        @click="onStopClick"
      >
        {{ t('panic.stop') }}
      </button>
      <PanicQuestion
        v-else-if="offering"
        key="offer"
        :question="t('panic.offer')"
        :accept="t('panic.interrupt')"
        :refuse="t('panic.leave')"
        @accept="panic.interrupt()"
        @refuse="offering = false"
      />
      <PanicQuestion
        v-else-if="confirming"
        key="confirm"
        :question="t('panic.confirm')"
        :accept="t('panic.confirmAllow')"
        :refuse="t('panic.keepBlocked')"
        @accept="onAllowConfirm"
        @refuse="confirming = false"
      />
      <button v-else key="allow" type="button" name="panic-allow" @mousedown.prevent @click="confirming = true">
        {{ t('panic.allow') }}
      </button>
    </div>
    <div v-if="status.blocked || interruptedText || failureText" class="notes">
      <strong v-if="status.blocked" role="alert">{{ t('panic.blocked') }}</strong>
      <span v-if="!status.saved && status.blocked" data-status="unsaved">{{ t('panic.unsaved') }}</span>
      <button
        v-if="!status.saved && status.blocked"
        type="button"
        name="panic-save"
        @mousedown.prevent
        @click="onStopClick"
      >
        {{ t('panic.saveAgain') }}
      </button>
      <span v-if="interruptedText" role="status">{{ interruptedText }}</span>
      <span v-if="failureText" class="failure" role="alert">{{ failureText }}</span>
    </div>
  </section>
</template>

<style scoped>
.panic {
  display: grid;
  gap: 4px;
  padding: 4px 8px;
  border-bottom: 1px solid var(--border);
}

.actions,
.notes {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  align-items: center;
  justify-content: flex-end;
}

.blocked {
  border-bottom: 2px solid var(--danger);
}

strong,
.failure,
[data-status='unsaved'] {
  color: var(--danger);
  overflow-wrap: anywhere;
}

button {
  padding: 2px 10px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background: var(--surface-raised);
  cursor: pointer;
}

.stop {
  border-color: var(--danger);
  color: var(--danger);
  font-weight: 600;
}
</style>
