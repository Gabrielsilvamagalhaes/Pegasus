<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Host } from '../../types/hosts/host'

defineProps<{ host: Host }>()
const emit = defineEmits<{ connect: []; edit: []; delete: [] }>()

const { t } = useI18n()
const confirming = ref(false)

function onConfirmDeleteClick(): void {
  confirming.value = false
  emit('delete')
}
</script>

<template>
  <li :data-host="host.id">
    <button type="button" class="connect" name="connect" @click="emit('connect')">
      <strong>{{ host.name }}</strong>
      <span>{{ t('hosts.list.target', { ...host }) }}</span>
      <span v-if="host.tags.length">{{ host.tags.join(', ') }}</span>
    </button>
    <div v-if="confirming" class="actions" role="alertdialog">
      <span>{{ t('hosts.delete.question', { name: host.name }) }}</span>
      <button type="button" name="confirm-delete" class="danger" @click="onConfirmDeleteClick">
        {{ t('hosts.delete.confirm') }}
      </button>
      <button type="button" name="cancel-delete" @click="confirming = false">
        {{ t('hosts.delete.cancel') }}
      </button>
    </div>
    <div v-else class="actions">
      <button type="button" name="edit" @click="emit('edit')">{{ t('hosts.list.edit') }}</button>
      <button type="button" name="delete" @click="confirming = true">
        {{ t('hosts.list.delete') }}
      </button>
    </div>
  </li>
</template>

<style scoped>
li {
  padding: 6px 0;
  border-bottom: 1px solid var(--border);
}

button {
  padding: 2px 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}

.connect {
  display: grid;
  width: 100%;
  border: 0;
  text-align: left;
  overflow-wrap: anywhere;
}

.connect span {
  color: var(--text-muted);
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding: 4px 8px 0;
}

.danger {
  color: var(--danger);
}
</style>
