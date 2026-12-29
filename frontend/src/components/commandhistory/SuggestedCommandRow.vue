<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import WindowIcon from '../icons/WindowIcon.vue'
import EditCommandForm from './EditCommandForm.vue'

defineProps<{ command: string; isEdited: boolean; canAdd?: boolean }>()
const emit = defineEmits<{
  edit: []
  cancel: []
  save: [command: string]
  remove: []
  add: []
}>()

const { t } = useI18n()
</script>

<template>
  <li>
    <EditCommandForm
      v-if="isEdited"
      :command="command"
      @save="(changed) => emit('save', changed)"
      @cancel="emit('cancel')"
    />
    <template v-else>
      <code>{{ command }}</code>
      <button
        v-if="canAdd"
        type="button"
        class="icon"
        name="keep-command"
        :aria-label="t('commandhistory.row.keep', { command })"
        :title="t('commandhistory.row.keepHint')"
        @click="emit('add')"
      >
        <WindowIcon name="bookmark" />
      </button>
      <button
        type="button"
        class="icon"
        name="edit-command"
        :aria-label="t('commandhistory.row.edit', { command })"
        :title="t('commandhistory.row.editHint')"
        @click="emit('edit')"
      >
        <WindowIcon name="pencil" />
      </button>
      <button
        type="button"
        class="icon"
        name="remove-command"
        :aria-label="t('commandhistory.row.remove', { command })"
        :title="t('commandhistory.row.removeHint')"
        @click="emit('remove')"
      >
        <WindowIcon name="trash" />
      </button>
    </template>
  </li>
</template>

<style scoped>
li {
  display: flex;
  gap: 2px;
  align-items: center;
  min-height: 36px;
  padding: 0 2px 0 10px;
}

li + li {
  border-top: 1px solid var(--surface-selected);
}

code {
  flex: 1;
  min-width: 0;
  padding: 7px 8px 7px 0;
  font: 400 13px / 1.45 var(--font-terminal);
  overflow-wrap: anywhere;
}
</style>
