<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { Forward, ForwardStatus } from '../../types/forward/forward'

const props = defineProps<{ forward: Forward; status: ForwardStatus | null }>()
const emit = defineEmits<{ start: []; stop: []; edit: []; remove: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const state = computed(() => props.status?.state ?? 'stopped')
const running = computed(() => state.value === 'active')
const failureText = computed(() => {
  const { code, params } = props.status ?? { code: '', params: {} }
  return code ? textOf({ code, params, detail: code }) : ''
})
</script>

<template>
  <li :data-forward="forward.id">
    <strong>{{ forward.label }}</strong>
    <span class="route">{{ t('forward.list.route', { ...forward }) }}</span>
    <span class="state" :class="state" role="status">{{ t(`forward.state.${state}`) }}</span>
    <button v-if="running" type="button" class="small" name="stop-forward" @click="emit('stop')">
      {{ t('forward.list.stop') }}
    </button>
    <button v-else type="button" class="small" name="start-forward" @click="emit('start')">
      {{ t('forward.list.start') }}
    </button>
    <button type="button" class="quiet small" name="edit-forward" @click="emit('edit')">
      {{ t('forward.list.edit') }}
    </button>
    <button type="button" class="quiet small" name="remove-forward" @click="emit('remove')">
      {{ t('forward.list.remove') }}
    </button>
    <p v-if="failureText" role="alert">{{ failureText }}</p>
  </li>
</template>

<style scoped>
li {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 6px;
  align-items: center;
  padding: 9px 12px;
  border: 1px solid var(--border);
  border-radius: 10px;
}

strong,
.route {
  flex: 1 0 100%;
  overflow-wrap: anywhere;
}

.route {
  color: var(--text-muted);
  font: 400 12px / 1.4 var(--font-terminal);
}

.state {
  flex: 1;
}

.active {
  color: var(--you);
}

.failed,
p {
  color: var(--danger);
}

p {
  flex-basis: 100%;
}
</style>
