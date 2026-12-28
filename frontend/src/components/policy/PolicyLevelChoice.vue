<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { PolicyLevel } from '../../types/policy/hostPolicy'

const props = defineProps<{ canBeAutomatic: boolean; disabled: boolean }>()
const level = defineModel<PolicyLevel>({ required: true })

const levels: readonly PolicyLevel[] = ['approve_all', 'allowlist', 'automatic']
const { t } = useI18n()

function isUnavailable(choice: PolicyLevel): boolean {
  return choice === 'automatic' && !props.canBeAutomatic
}

function hintOf(choice: PolicyLevel): string {
  return t(isUnavailable(choice) ? 'policy.automaticUnavailable' : `policy.levels.${choice}.hint`)
}
</script>

<template>
  <fieldset :disabled="disabled">
    <legend>{{ t('policy.question') }}</legend>
    <label v-for="choice in levels" :key="choice" :class="{ chosen: choice === level }">
      <input
        v-model="level"
        type="radio"
        name="policy-level"
        :value="choice"
        :disabled="isUnavailable(choice)"
      />
      <span class="text">
        <strong>{{ t(`policy.levels.${choice}.name`) }}</strong>
        <span class="hint">{{ hintOf(choice) }}</span>
      </span>
    </label>
  </fieldset>
</template>

<style scoped>
fieldset {
  display: grid;
  gap: 2px;
}

legend {
  margin-bottom: 10px;
  padding: 0;
  font: 600 15px / 1.35 var(--font-ui);
}

label {
  display: flex;
  gap: 12px;
  align-items: flex-start;
  padding: 10px 12px;
  border-radius: var(--radius);
}

.chosen {
  background: var(--surface-selected);
}

.text {
  display: grid;
  gap: 2px;
}

.hint {
  color: var(--text-muted);
}
</style>
