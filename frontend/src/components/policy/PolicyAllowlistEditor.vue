<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{ disabled: boolean }>()
const emit = defineEmits<{ save: []; restore: [] }>()
/** One entry per line. */
const typed = defineModel<string>({ required: true })

const { t } = useI18n()
</script>

<template>
  <!-- novalidate: the backend names the entry it refuses, the browser would not. -->
  <form novalidate @submit.prevent="emit('save')">
    <label for="policy-allowlist">{{ t('policy.allowlist.label') }}</label>
    <textarea
      id="policy-allowlist"
      v-model="typed"
      name="policy-allowlist"
      rows="8"
      autocomplete="off"
      spellcheck="false"
      aria-describedby="policy-allowlist-hint"
      :disabled="disabled"
    />
    <p id="policy-allowlist-hint">{{ t('policy.allowlist.hint') }}</p>
    <div class="actions">
      <button type="submit" :disabled="disabled">{{ t('policy.allowlist.save') }}</button>
      <button type="button" name="restore" :disabled="disabled" @click="emit('restore')">
        {{ t('policy.allowlist.restore') }}
      </button>
    </div>
  </form>
</template>

<style scoped>
form {
  display: grid;
  gap: 6px;
}

label,
p {
  margin: 0;
  color: var(--text-muted);
}

textarea {
  width: 100%;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface-raised);
  color: var(--text);
  font: 13px / 1.45 var(--font-terminal);
  resize: vertical;
}

.actions {
  display: flex;
  gap: 10px;
}

button {
  padding: 6px 12px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}
</style>
