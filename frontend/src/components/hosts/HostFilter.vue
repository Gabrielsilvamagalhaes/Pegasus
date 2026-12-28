<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useHostStore } from '../../stores/hosts/useHostStore'
import WindowIcon from '../icons/WindowIcon.vue'

const { t } = useI18n()
const store = useHostStore()
</script>

<template>
  <div class="filter">
    <WindowIcon name="search" :size="14" />
    <input
      v-model="store.filter"
      name="host-filter"
      type="search"
      spellcheck="false"
      :placeholder="t('hosts.list.filter')"
      :aria-label="t('hosts.list.filter')"
    />
  </div>
</template>

<style scoped>
.filter {
  position: relative;
  flex: none;
  margin: 0 0 4px 4px;
  color: var(--text-muted);
}

svg {
  position: absolute;
  top: 9px;
  left: 11px;
}

input {
  min-height: 32px;
  padding-left: 32px;
}
</style>
