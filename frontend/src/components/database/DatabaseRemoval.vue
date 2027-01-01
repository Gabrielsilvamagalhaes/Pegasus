<script setup lang="ts">
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSavedQueries } from '../../composables/database/useSavedQueries'
import type { DatabaseService } from '../../services/database/databaseService'
import { queryBookServiceKey } from '../../services/database/queryBookService'
import { useQueryBookStore } from '../../stores/database/useQueryBookStore'
import type { DatabaseConnection } from '../../types/database/connection'
import WindowDialog from '../window/WindowDialog.vue'

/** Deletes a saved connection, once the user confirmed it. */
const props = defineProps<{
  connection: DatabaseConnection
  service: DatabaseService
  disabled: boolean
}>()
const emit = defineEmits<{ confirm: [] }>()

const { t } = useI18n()
const isAsking = ref(false)
const store = useQueryBookStore()
const book = inject(queryBookServiceKey, null)
const saved = book && useSavedQueries(book, props.service)
/** Those of all connections stay. */
const ownQueries = computed(
  () => store.saved[props.connection.id]?.items.filter(({ inAll }) => !inAll).length ?? 0,
)

/** A connection that is not open has not read its queries yet. */
function onDeleteClick(): void {
  isAsking.value = true
  void saved?.load(props.connection.id)
}

function onConfirmClick(): void {
  isAsking.value = false
  emit('confirm')
}
</script>

<template>
  <button
    type="button"
    class="danger remove"
    name="delete-database"
    :disabled="disabled"
    @click="onDeleteClick"
  >
    {{ t('database.form.delete') }}
  </button>
  <WindowDialog v-model:open="isAsking" :title="t('database.form.deleteTitle', { name: connection.name })">
    <p>{{ t('database.form.deleteText', ownQueries) }}</p>
    <div class="actions">
      <button type="button" name="keep-database" @click="isAsking = false">
        {{ t('database.form.keep') }}
      </button>
      <button type="button" class="danger" name="confirm-delete-database" @click="onConfirmClick">
        {{ t('database.form.delete') }}
      </button>
    </div>
  </WindowDialog>
</template>

<style scoped>
.remove {
  margin-left: auto;
}

.actions {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}
</style>
