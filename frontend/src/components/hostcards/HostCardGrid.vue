<script setup lang="ts">
import { inject, shallowRef, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAllowedHosts } from '../../composables/agentaccess/useAllowedHosts'
import { useLastConnections } from '../../composables/hostcards/useLastConnections'
import { useMinuteClock } from '../../composables/hostcards/useMinuteClock'
import { agentAccessServiceKey } from '../../services/agentaccess/agentAccessService'
import { lastConnectionServiceKey } from '../../services/hostcards/lastConnectionService'
import { useHostIconStore } from '../../stores/hosticons/useHostIconStore'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { Host, HostId } from '../../types/hosts/host'
import HostCard from './HostCard.vue'

const props = defineProps<{ hosts: readonly Host[]; current: Host | null }>()
const emit = defineEmits<{ point: [host: Host]; connect: [host: Host] }>()

const { t } = useI18n()
const store = useHostStore()
const icons = useHostIconStore()
const now = useMinuteClock()
// Both optional, as in HostList.vue: without them no host is marked, and none has a date.
const access = inject(agentAccessServiceKey, null)
const allowed = access ? useAllowedHosts(access) : shallowRef<ReadonlySet<HostId>>(new Set())
const connections = inject(lastConnectionServiceKey, null)
if (connections) useLastConnections(connections)

const grid = useTemplateRef<HTMLElement>('grid')
watch(
  () => props.current?.id,
  () => grid.value?.querySelector('.current')?.scrollIntoView?.({ block: 'nearest' }),
  { flush: 'post' },
)

/** How many cards are side by side, which the width of the window decides. */
function columns(): number {
  if (!grid.value) return 1
  return getComputedStyle(grid.value).gridTemplateColumns.split(' ').length
}
defineExpose({ columns })
</script>

<template>
  <ul ref="grid" :aria-label="t('hostcards.title')">
    <HostCard
      v-for="host in hosts"
      :key="host.id"
      :host="host"
      :icon="icons.iconOf(host.id)"
      :agent-allowed="allowed.has(host.id)"
      :current="host.id === current?.id"
      :now="now"
      @pointermove="emit('point', host)"
      @focusin="emit('point', host)"
      @connect="emit('connect', host)"
      @edit="store.openEditor(host)"
    />
  </ul>
</template>

<style scoped>
ul {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 280px), 1fr));
  gap: 14px;
  padding: 0;
  list-style: none;
}
</style>
