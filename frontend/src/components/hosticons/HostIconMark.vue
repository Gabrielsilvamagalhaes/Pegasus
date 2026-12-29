<script setup lang="ts">
import { computed } from 'vue'
import {
  type HostSymbol,
  hostSymbols,
  type ShownHostIcon,
  symbolTints,
} from '../../types/hosticons/hostIcon'
import SystemLogo from '../icons/SystemLogo.vue'
import { isSystemName } from '../icons/systemLogos'
import WindowIcon from '../icons/WindowIcon.vue'

/** The icon of a host. Decoration: the name of the host is beside it. */
const props = withDefaults(defineProps<{ shown: ShownHostIcon; size?: number }>(), { size: 16 })

const system = computed(() => {
  const { icon, system } = props.shown
  const name = icon.kind === 'automatic' ? system : icon.kind === 'system' ? icon.name : ''
  return isSystemName(name) ? name : null
})
/** A server, for a name that a newer version saved too. */
const symbol = computed<HostSymbol>(
  () => hostSymbols.find((name) => name === props.shown.icon.name) ?? 'server',
)
const color = computed(() => {
  const { kind, tint } = props.shown.icon
  if (kind !== 'symbol') return 'var(--text-muted)'
  return Object.entries(symbolTints).find(([name]) => name === tint)?.[1] ?? symbolTints.white
})
</script>

<template>
  <img
    v-if="shown.icon.kind === 'image'"
    :src="shown.icon.image"
    alt=""
    :width="size"
    :height="size"
  />
  <SystemLogo v-else-if="system" :name="system" :size="size" :data-system="system" />
  <WindowIcon v-else :name="symbol" :size="size" class="symbol" :style="{ '--tint': color }" :data-symbol="symbol" />
</template>

<style scoped>
img {
  flex: none;
  border-radius: 3px;
}

.symbol {
  color: var(--tint);
}
</style>
