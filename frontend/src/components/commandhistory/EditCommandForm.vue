<script setup lang="ts">
import { onMounted, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ command: string }>()
const emit = defineEmits<{ save: [command: string]; cancel: [] }>()

const { t } = useI18n()
const field = useTemplateRef<HTMLInputElement>('field')
const draft = ref(props.command)

onMounted(() => field.value?.focus())

function onEditSubmit(): void {
  if (draft.value.trim()) emit('save', draft.value)
}
</script>

<template>
  <form novalidate @submit.prevent="onEditSubmit" @keydown.esc.stop.prevent="emit('cancel')">
    <input
      ref="field"
      v-model="draft"
      name="edited-command"
      :aria-label="t('commandhistory.row.field')"
      autocomplete="off"
      spellcheck="false"
    />
    <button type="button" class="quiet" name="cancel-command" @click="emit('cancel')">
      {{ t('commandhistory.row.cancel') }}
    </button>
    <button type="submit" name="save-command">{{ t('commandhistory.row.save') }}</button>
  </form>
</template>

<style scoped>
form {
  display: flex;
  flex: 1;
  flex-wrap: wrap;
  gap: 6px;
  justify-content: flex-end;
  min-width: 0;
  padding: 6px 6px 6px 0;
}

input {
  font-family: var(--font-terminal);
}
</style>
