<script setup lang="ts">
import { ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'

/** `add` tells whether the command was kept: what is typed stays when it was not. */
const props = defineProps<{ add: (command: string) => Promise<boolean> }>()
const emit = defineEmits<{ typed: [] }>()

const { t } = useI18n()
const fieldId = useId()
const draft = ref('')

async function onAddSubmit(): Promise<void> {
  if (draft.value.trim() && (await props.add(draft.value))) draft.value = ''
}
</script>

<template>
  <form novalidate @submit.prevent="onAddSubmit">
    <label :for="fieldId">{{ t('commandhistory.add.label') }}</label>
    <div>
      <input
        :id="fieldId"
        v-model="draft"
        name="new-command"
        :placeholder="t('commandhistory.add.example')"
        autocomplete="off"
        spellcheck="false"
        @input="emit('typed')"
      />
      <button type="submit" name="add-command">{{ t('commandhistory.add.submit') }}</button>
    </div>
  </form>
</template>

<style scoped>
form {
  display: grid;
  gap: 6px;
}

label {
  color: var(--text-muted);
}

div {
  display: flex;
  gap: 8px;
}

input {
  font-family: var(--font-terminal);
}
</style>
