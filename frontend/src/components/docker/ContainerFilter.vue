<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import WindowIcon from '../icons/WindowIcon.vue'

/** Finds containers by name, image or project, beside how many run. */
defineProps<{ counts: { up: number; all: number } }>()
const filter = defineModel<string>({ required: true })
const { t } = useI18n()
</script>

<template>
  <div class="filter">
    <div class="field">
      <WindowIcon name="search" :size="14" />
      <input
        v-model="filter"
        name="container-filter"
        :aria-label="t('docker.containers.filter')"
        :placeholder="t('docker.containers.filter')"
        spellcheck="false"
      />
    </div>
    <span role="status">{{ t('docker.containers.running', counts) }}</span>
  </div>
</template>

<style scoped>
.filter {
  display: flex;
  gap: 10px;
  align-items: center;
  color: var(--text-muted);
}

.field {
  position: relative;
  display: flex;
  flex: 1;
  align-items: center;
  min-width: 0;
}

svg {
  position: absolute;
  left: 10px;
}

input {
  min-height: 32px;
  padding-left: 32px;
}

span {
  flex: none;
}

/* A short window gives its rows to the containers. */
@media (max-height: 460px) {
  .filter {
    display: none;
  }
}
</style>
