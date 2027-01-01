<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHostStore } from '../../stores/hosts/useHostStore'
import WindowIcon from '../icons/WindowIcon.vue'
import FirstHostsImport from './FirstHostsImport.vue'

/** What stands in place of the cards until the first host is saved. */
const { t } = useI18n()
const store = useHostStore()
const isImporting = ref(false)
</script>

<template>
  <section class="no-hosts">
    <h2>{{ t('hostcards.empty.title') }}</h2>
    <p>{{ t('hostcards.empty.explanation') }}</p>
    <div class="actions">
      <button type="button" class="primary" name="add-first-card" @click="store.openEditor(null)">
        <WindowIcon name="plus" />
        {{ t('hosts.list.add') }}
      </button>
      <button type="button" name="import-first-hosts" @click="isImporting = true">
        {{ t('hostcards.empty.import') }}
      </button>
    </div>
    <FirstHostsImport v-if="isImporting" @closed="isImporting = false" />
  </section>
</template>

<style scoped>
.no-hosts {
  display: grid;
  gap: 14px;
  justify-items: center;
  padding: 40px 16px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: color-mix(in srgb, var(--surface-raised) 65%, var(--surface));
  text-align: center;
}

p {
  max-width: 46ch;
  color: var(--text-muted);
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  justify-content: center;
}
</style>
