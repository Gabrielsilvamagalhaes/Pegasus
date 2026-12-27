<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useHostStore } from '../../stores/hosts/useHostStore'

const { t } = useI18n()
const store = useHostStore()
</script>

<template>
  <div class="filters">
    <input
      v-model="store.nameFilter"
      name="name-filter"
      type="search"
      spellcheck="false"
      :placeholder="t('hosts.filter.name')"
      :aria-label="t('hosts.filter.name')"
    />
    <select v-model="store.tagFilter" name="tag-filter" :aria-label="t('hosts.filter.tag')">
      <option value="">{{ t('hosts.filter.allTags') }}</option>
      <option v-for="tag in store.allTags" :key="tag" :value="tag">{{ tag }}</option>
    </select>
  </div>
</template>

<style scoped>
.filters {
  display: grid;
  gap: 6px;
}

input,
select {
  width: 100%;
  padding: 5px 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface-raised);
  color: var(--text);
  font: inherit;
}
</style>
