<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{ disabled: boolean }>()
const emit = defineEmits<{ restore: [] }>()
/** One entry per line. */
const typed = defineModel<string>({ required: true })

const { t } = useI18n()
</script>

<template>
  <div class="allowlist">
    <div class="heading">
      <label for="policy-allowlist">{{ t('policy.allowlist.label') }}</label>
      <button
        type="button"
        class="quiet small"
        name="restore"
        :disabled="disabled"
        @click="emit('restore')"
      >
        {{ t('policy.allowlist.restore') }}
      </button>
    </div>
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
  </div>
</template>

<style scoped>
.allowlist {
  display: grid;
  gap: 6px;
}

.heading {
  display: flex;
  gap: 12px;
  align-items: center;
  justify-content: space-between;
}

label,
p {
  color: var(--text-muted);
}
</style>
