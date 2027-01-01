<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  type Container,
  type ContainerCondition,
  type ContainerSearch,
  containerConditions,
} from '../../types/docker/docker'
import PanelFilter, { type PanelFilterChoice } from '../window/PanelFilter.vue'
import ContainerDot from './ContainerDot.vue'

/** Finds containers by name, image or project, and by their state. */
const props = defineProps<{ containers: readonly Container[] }>()
const search = defineModel<ContainerSearch>({ required: true })
const { t } = useI18n()
const choices = computed((): PanelFilterChoice<ContainerCondition>[] => [
  { state: null, text: t('docker.containers.all'), count: props.containers.length },
  ...containerConditions.map((state) => ({
    state,
    text: t(`docker.state.${state}`),
    count: props.containers.filter(({ condition }) => condition === state).length,
  })),
])
</script>

<template>
  <PanelFilter
    name="container-filter"
    :label="t('docker.containers.filter')"
    :states-label="t('docker.containers.byState')"
    :choices="choices"
    :text="search.text"
    :state="search.condition"
    @update:text="(text) => (search = { ...search, text })"
    @update:state="(condition) => (search = { ...search, condition })"
  >
    <template #default="{ state }">
      <ContainerDot :condition="state" :working="false" aria-hidden="true" />
    </template>
  </PanelFilter>
</template>
