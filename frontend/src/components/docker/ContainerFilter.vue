<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  type Container,
  type ContainerSearch,
  containerConditions,
} from '../../types/docker/docker'
import WindowIcon from '../icons/WindowIcon.vue'
import ContainerDot from './ContainerDot.vue'

/** Finds containers by name, image or project, and by their state. */
const props = defineProps<{ containers: readonly Container[] }>()
const search = defineModel<ContainerSearch>({ required: true })
const { t } = useI18n()
const choices = computed(() => [
  { condition: null, name: 'all', count: props.containers.length },
  ...containerConditions.map((condition) => ({
    condition,
    name: condition,
    count: props.containers.filter((container) => container.condition === condition).length,
  })),
])

function onTextInput(event: Event): void {
  if (!(event.target instanceof HTMLInputElement)) return
  search.value = { ...search.value, text: event.target.value }
}
</script>

<template>
  <div class="filter">
    <WindowIcon name="search" :size="14" />
    <input
      :value="search.text"
      name="container-filter"
      :aria-label="t('docker.containers.filter')"
      :placeholder="t('docker.containers.filter')"
      spellcheck="false"
      @input="onTextInput"
    />
  </div>
  <fieldset :aria-label="t('docker.containers.byState')">
    <button
      v-for="{ condition, name, count } in choices"
      :key="name"
      type="button"
      :name="`show-${name}`"
      :aria-pressed="search.condition === condition"
      @click="search = { ...search, condition }"
    >
      <ContainerDot v-if="condition" :condition="condition" :working="false" aria-hidden="true" />
      {{ t(condition ? `docker.state.${condition}` : 'docker.containers.all') }}
      <span>{{ count }}</span>
    </button>
  </fieldset>
</template>

<style scoped>
.filter {
  position: relative;
  display: flex;
  align-items: center;
  color: var(--text-muted);
}

svg {
  position: absolute;
  left: 10px;
}

input {
  min-height: 32px;
  padding-left: 32px;
}

fieldset {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

button {
  display: inline-flex;
  flex: none;
  gap: 6px;
  align-items: center;
  min-height: 28px;
  padding: 0 10px;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: transparent;
  color: var(--text-muted);
  font-size: 12px;
}

button[aria-pressed="true"] {
  border-color: var(--you);
  background: var(--surface-selected);
  color: var(--text);
}

button > span:last-child {
  font-weight: 400;
}

/* A short window gives its rows to the containers. */
@media (max-height: 460px) {
  .filter {
    display: none;
  }
}
</style>
