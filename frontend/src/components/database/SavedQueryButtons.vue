<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { QuerySaving } from '../../composables/database/useQuerySaving'
import WindowIcon from '../icons/WindowIcon.vue'

/** Saves the query of a tab, or says that it is saved. */
const props = defineProps<{ saving: QuerySaving }>()

const { t } = useI18n()
const { keeping, isBlank, askName, saveChanges } = props.saving
</script>

<template>
  <button
    v-if="keeping === 'new'"
    type="button"
    name="save-query"
    :disabled="isBlank"
    :title="t('querybook.bar.saveKeys')"
    @click="askName()"
  >
    <WindowIcon name="bookmark" :size="15" />
    {{ t('querybook.bar.save') }}
  </button>
  <span v-else-if="keeping === 'saved'" class="saved">
    <WindowIcon name="bookmark" :size="15" />
    {{ t('querybook.bar.saved') }}
  </span>
  <template v-else>
    <button
      type="button"
      name="save-query-changes"
      :disabled="isBlank"
      :title="t('querybook.bar.saveChangesKeys')"
      @click="saveChanges()"
    >
      <WindowIcon name="bookmark" :size="15" />
      {{ t('querybook.bar.saveChanges') }}
    </button>
    <button type="button" name="save-query-copy" :disabled="isBlank" @click="askName()">
      {{ t('querybook.bar.saveCopy') }}
    </button>
  </template>
</template>

<style scoped>
button {
  min-height: 32px;
  padding: 0 12px;
}

.saved {
  display: flex;
  gap: 7px;
  align-items: center;
  padding: 0 6px;
  color: var(--text-muted);
}

.saved svg {
  color: var(--you);
  fill: currentcolor;
}
</style>
