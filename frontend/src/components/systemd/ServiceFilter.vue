<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { isInState } from '../../composables/systemd/serviceGroups'
import {
  type ServiceFilterState,
  type ServiceSearch,
  type SystemdUnit,
  serviceFilters,
} from '../../types/systemd/systemd'
import PanelFilter, { type PanelFilterChoice } from '../window/PanelFilter.vue'
import ServiceDot from './ServiceDot.vue'

/** Finds services by name or by what they are, and by their state. */
const props = defineProps<{ services: readonly SystemdUnit[] }>()
const search = defineModel<ServiceSearch>({ required: true })
const { t } = useI18n()
const choices = computed((): PanelFilterChoice<ServiceFilterState>[] => [
  { state: null, text: t('systemd.filters.all'), count: props.services.length },
  ...serviceFilters.map((state) => ({
    state,
    text: t(`systemd.filters.${state}`),
    count: props.services.filter((item) => isInState(item, state)).length,
  })),
])
</script>

<template>
  <PanelFilter
    name="service-filter"
    :label="t('systemd.filter')"
    :states-label="t('systemd.byState')"
    :choices="choices"
    :text="search.text"
    :state="search.state"
    @update:text="(text) => (search = { ...search, text })"
    @update:state="(state) => (search = { ...search, state })"
  >
    <template #default="{ state }"><ServiceDot :state="state" aria-hidden="true" /></template>
  </PanelFilter>
</template>
