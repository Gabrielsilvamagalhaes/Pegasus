<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AlertLimit, AlertMetric } from '../../types/serveralert/serverAlert'

/** One limit. A number counts once the field is left or Enter is pressed, not at every key. */
const props = defineProps<{ metric: AlertMetric; limit: AlertLimit }>()
const emit = defineEmits<{ change: [limit: AlertLimit] }>()

const { t } = useI18n()
const typed = ref('')
const isInvalid = ref(false)

watch(
  () => props.limit.percent,
  (percent) => {
    typed.value = String(percent)
    isInvalid.value = false
  },
  { immediate: true },
)

function onPercentChange(): void {
  const text = typed.value.trim()
  isInvalid.value = !/^[1-9]\d?$/.test(text)
  if (!isInvalid.value) emit('change', { ...props.limit, percent: Number(text) })
}

function onSwitchChange(event: Event): void {
  emit('change', { ...props.limit, isOn: (event.target as HTMLInputElement).checked })
}
</script>

<template>
  <div class="limit">
    <label class="name">
      <input type="checkbox" :name="`alert-${metric}`" :checked="limit.isOn" @change="onSwitchChange" />
      {{ t(`serveralert.metrics.${metric}`) }}
    </label>
    <span>{{ t('serveralert.above') }}</span>
    <span class="field" :class="{ off: !limit.isOn, invalid: isInvalid }">
      <input
        v-model="typed"
        type="text"
        inputmode="numeric"
        maxlength="2"
        :name="`limit-${metric}`"
        :disabled="!limit.isOn"
        :aria-label="t('serveralert.percent', { name: t(`serveralert.metrics.${metric}`) })"
        :aria-invalid="isInvalid"
        @change="onPercentChange"
      />
      %
    </span>
    <span>{{ t(`serveralert.lasting.${metric}`) }}</span>
    <p v-if="isInvalid" class="failure" role="alert">{{ t('serveralert.invalid') }}</p>
  </div>
</template>

<style scoped>
.limit {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 8px;
  align-items: center;
  min-height: 34px;
  color: var(--text-muted);
}

.name {
  display: flex;
  gap: 10px;
  align-items: center;
  width: 92px;
  color: var(--text);
}

.field {
  display: flex;
  gap: 2px;
  align-items: center;
  height: 30px;
  padding: 0 9px;
  border: 1px solid var(--field-border);
  border-radius: var(--radius);
  background: var(--surface);
}

.field input {
  width: 20px;
  min-height: 0;
  padding: 0;
  border: 0;
  outline: none;
  background: transparent;
  text-align: right;
}

.field:focus-within {
  outline: 2px solid var(--you);
  outline-offset: 1px;
}

.field.off {
  opacity: 0.5;
}

.field.invalid {
  border-color: var(--danger);
}

.failure {
  flex-basis: 100%;
}
</style>
