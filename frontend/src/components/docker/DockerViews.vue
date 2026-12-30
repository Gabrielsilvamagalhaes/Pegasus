<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { type DockerView, dockerViews } from '../../types/docker/docker'

/** Chooses what the panel shows. */
const view = defineModel<DockerView>({ required: true })
const { t } = useI18n()
</script>

<template>
  <fieldset data-glass-thumb :aria-label="t('docker.views.title')">
    <button
      v-for="name in dockerViews"
      :key="name"
      type="button"
      class="quiet"
      :name="`docker-${name}`"
      :aria-pressed="view === name"
      @click="view = name"
    >
      {{ t(`docker.views.${name}`) }}
    </button>
  </fieldset>
</template>

<style scoped>
fieldset {
  display: flex;
  flex: none;
  gap: 2px;
  margin: 0 10px;
  padding: 2px;
  border-radius: 9px;
  background: var(--surface-raised);
}

button {
  flex: 1 1 auto;
  min-height: 28px;
  padding: 0 3px;
  border-radius: 7px;
  color: var(--text-muted);
  font-size: 12.5px;
}

button[aria-pressed="true"] {
  background: var(--surface-selected);
  color: var(--text);
}
</style>
