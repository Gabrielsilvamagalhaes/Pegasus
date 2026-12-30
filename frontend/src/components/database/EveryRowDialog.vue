<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { EveryRowQuestion } from '../../types/database/document'
import WindowDialog from '../window/WindowDialog.vue'

/** Asks before a query without WHERE reaches every row of a table. */
const props = defineProps<{ question: EveryRowQuestion | null }>()
const emit = defineEmits<{ confirm: []; dismiss: [] }>()

const { t, n } = useI18n()
const isOpen = computed({
  get: () => props.question !== null,
  set: (open) => {
    if (!open && props.question) emit('dismiss')
  },
})
const verb = computed(() => props.question?.verb ?? 'delete')
const title = computed(() => {
  const table = props.question?.table
  return table
    ? t(`database.everyRow.${verb.value}`, { table })
    : t(`database.everyRow.${verb.value}Unknown`)
})
/** Null where the server could not count them in time. */
const count = computed(() => (props.question?.rows ? Number(props.question.rows) : null))
const text = computed(() =>
  count.value === null
    ? t('database.everyRow.textUnknown')
    : t('database.everyRow.text', { count: n(count.value) }, count.value),
)
const answer = computed(() =>
  count.value === null
    ? t(`database.everyRow.${verb.value}All`)
    : t(`database.everyRow.${verb.value}Rows`, { count: n(count.value) }, count.value),
)
</script>

<template>
  <WindowDialog v-model:open="isOpen" :title="title">
    <p>{{ text }}</p>
    <div class="actions">
      <button type="button" name="cancel-every-row" @click="isOpen = false">
        {{ t('database.everyRow.cancel') }}
      </button>
      <button type="button" class="danger" name="confirm-every-row" @click="emit('confirm')">
        {{ answer }}
      </button>
    </div>
  </WindowDialog>
</template>

<style scoped>
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  justify-content: flex-end;
}
</style>
