<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { PolicyLevel } from '../../types/policy/hostPolicy'

const props = defineProps<{ level: PolicyLevel; canBeAutomatic: boolean; disabled: boolean }>()
const emit = defineEmits<{ choose: [level: PolicyLevel] }>()

const levels: readonly PolicyLevel[] = ['approve_all', 'allowlist', 'automatic']
const { t } = useI18n()

function isUnavailable(level: PolicyLevel): boolean {
  return level === 'automatic' && !props.canBeAutomatic
}

function hintOf(level: PolicyLevel): string {
  return t(isUnavailable(level) ? 'policy.automaticUnavailable' : `policy.levels.${level}.hint`)
}

function onLevelChange(event: Event, level: PolicyLevel): void {
  emit('choose', level)
  // The element changed by itself. It follows the saved level, which a change
  // that fails leaves as it was.
  const group = (event.target as HTMLInputElement).closest('fieldset')
  for (const input of group?.querySelectorAll('input') ?? []) {
    input.checked = input.value === props.level
  }
}
</script>

<template>
  <fieldset :disabled="disabled">
    <legend>{{ t('policy.question') }}</legend>
    <div v-for="choice in levels" :key="choice">
      <label>
        <input
          type="radio"
          name="policy-level"
          :value="choice"
          :checked="choice === level"
          :disabled="isUnavailable(choice)"
          :aria-describedby="`policy-hint-${choice}`"
          @change="onLevelChange($event, choice)"
        />
        {{ t(`policy.levels.${choice}.name`) }}
      </label>
      <p :id="`policy-hint-${choice}`">{{ hintOf(choice) }}</p>
    </div>
  </fieldset>
</template>

<style scoped>
fieldset {
  display: grid;
  gap: 10px;
  margin: 0;
  padding: 0;
  border: 0;
}

legend {
  margin-bottom: 8px;
  padding: 0;
  color: var(--text-muted);
}

label {
  display: flex;
  gap: 8px;
  align-items: center;
}

input {
  width: 16px;
  height: 16px;
  margin: 0;
  accent-color: var(--accent);
}

p {
  margin: 2px 0 0 24px;
  color: var(--text-muted);
}
</style>
