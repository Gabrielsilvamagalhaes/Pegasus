<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { InputKey } from '../../types/inputapproval/inputQuestion'

const props = defineProps<{ keys: InputKey[] }>()

const { t } = useI18n()
/** The keys that send a line or end the input. Only they can make a shell run the text. */
const submitting = ['enter', 'ctrl+d'] as const
const pressed = computed(() =>
  submitting
    .map((key) => ({ key, count: props.keys.filter((other) => other === key).length }))
    .filter(({ count }) => count > 0),
)
const isWarning = (key: InputKey, count: number) => key === 'ctrl+d' || count > 1
</script>

<template>
  <p v-if="pressed.length === 0" data-field="submits">{{ t('inputapproval.submits.none') }}</p>
  <p
    v-for="{ key, count } in pressed"
    :key="key"
    data-field="submits"
    :class="{ warning: isWarning(key, count) }"
  >
    {{ t(`inputapproval.submits.${key}`, { count }, count) }}
  </p>
</template>

<style scoped>
p {
  margin: 0;
}

.warning {
  color: var(--danger);
}
</style>
