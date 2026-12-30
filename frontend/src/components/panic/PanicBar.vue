<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePanic } from '../../composables/panic/usePanic'
import { useFailureText } from '../../composables/useFailureText'
import type { PanicService } from '../../services/panic/panicService'
import WindowIcon from '../icons/WindowIcon.vue'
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

// The tray only brings the user to the question. It comes before the one about Ctrl+C,
// which can still be on its way after a stop from the tray.
onBeforeUnmount(
  props.service.onAllowWanted(() => {
    confirming.value = true
  }),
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
  <!-- Always in the same place, also with the agent blocked: nothing else moves there. -->
  <div class="place">
    <button
      v-if="!status.blocked"
      type="button"
      name="panic-stop"
      class="danger stop"
      data-glass="cap"
      data-glass-tone="danger"
      @mousedown.prevent
      @click="onStopClick"
    >
      <WindowIcon name="stop" />
      {{ t('panic.stop') }}
    </button>
    <span v-else class="stopped" data-glass="cap" data-glass-tone="danger">
      <WindowIcon name="stop" />
      {{ t('panic.stopped') }}
    </span>
  </div>
  <section
    v-if="status.blocked || interruptedText || failureText"
    class="report"
    data-glass="content"
    :class="{ blocked: status.blocked }"
  >
    <div class="notes">
      <strong v-if="status.blocked" role="alert">{{ t('panic.blocked') }}</strong>
      <span v-if="!status.saved && status.blocked" data-status="unsaved">{{ t('panic.unsaved') }}</span>
      <button
        v-if="!status.saved && status.blocked"
        type="button"
        class="small"
        name="panic-save"
        @mousedown.prevent
        @click="onStopClick"
      >
        {{ t('panic.saveAgain') }}
      </button>
      <span v-if="interruptedText" role="status">{{ interruptedText }}</span>
      <span v-if="failureText" class="failure" role="alert">{{ failureText }}</span>
    </div>
    <!-- What allows the agent again asks first. Keys keep the buttons apart: a focused
         one never turns into another. -->
    <div v-if="status.blocked" class="actions" data-row="actions">
      <PanicQuestion
        v-if="confirming"
        key="confirm"
        :question="t('panic.confirm')"
        :accept="t('panic.confirmAllow')"
        :refuse="t('panic.keepBlocked')"
        @accept="onAllowConfirm"
        @refuse="confirming = false"
      />
      <PanicQuestion
        v-else-if="offering"
        key="offer"
        :question="t('panic.offer')"
        :accept="t('panic.interrupt')"
        :refuse="t('panic.leave')"
        @accept="panic.interrupt()"
        @refuse="offering = false"
      />
      <button v-else key="allow" type="button" name="panic-allow" @mousedown.prevent @click="confirming = true">
        {{ t('panic.allow') }}
      </button>
    </div>
  </section>
</template>

<style scoped>
.place {
  display: flex;
  flex: none;
  justify-content: flex-end;
  /* panicWidth in headerPlaces.ts. */
  min-width: 116px;
}

.stop,
.stopped {
  min-height: 28px;
  padding: 0 11px;
}

.stop {
  background: var(--surface-raised);
}

.stopped {
  display: flex;
  gap: 6px;
  align-items: center;
  /* As wide as the button, so that nothing beside it moves. */
  padding: 0;
  color: var(--danger);
  font-weight: 600;
}

/* A row of its own under the header, so it covers no question to the user. */
.report {
  display: flex;
  flex: 1 0 100%;
  flex-wrap: wrap;
  gap: 8px 16px;
  align-items: center;
  order: 1;
  min-width: 0;
  padding: 8px 10px 8px 16px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-raised);
}

.blocked {
  border-color: var(--danger);
  background: var(--surface-failure);
}

.notes {
  display: flex;
  flex: 1;
  flex-wrap: wrap;
  gap: 4px 12px;
  align-items: center;
  min-width: 200px;
}

/* The end of the row, under the button that was pressed. */
.actions {
  display: flex;
  justify-content: flex-end;
  margin-left: auto;
}

.actions:has(fieldset) {
  flex: 1 0 100%;
}

strong,
[data-status='unsaved'] {
  color: var(--danger);
  overflow-wrap: anywhere;
}
</style>
