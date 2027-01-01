<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDockerRead } from '../../composables/docker/useDockerRead'
import type { ServerPorts } from '../../composables/serverports/useServerPorts'
import type { ServerPortsService } from '../../services/serverports/serverPortsService'
import type { SessionTab } from '../../types/tabs/tab'
import DockerButton from '../docker/DockerButton.vue'
import GlassPlate from '../glass/GlassPlate.vue'
import PortNumberForm from './PortNumberForm.vue'
import PortsList from './PortsList.vue'

/** The ports of the server of a tab, over the bar under its terminal. */
const props = defineProps<{ tab: SessionTab; service: ServerPortsService; ports: ServerPorts }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
// A server that is not saved has no name.
const host = computed(() => props.tab.label || props.tab.address)
const { value, failure, isReading, read } = useDockerRead(
  () => props.service.listening(props.tab.sessionId),
  [() => props.tab.sessionId],
)
const popover = useTemplateRef<HTMLElement>('popover')
const before = document.activeElement
onMounted(() => popover.value?.focus())

/** The keys go back to where they were, which mostly is the terminal. */
function onLeave(): void {
  if (before instanceof HTMLElement) before.focus()
  emit('close')
}
</script>

<template>
  <div
    ref="popover"
    class="ports-popover"
    role="dialog"
    tabindex="-1"
    :aria-label="t('serverports.title', { host })"
    :aria-busy="isReading"
    data-glass="over"
    @keydown.esc.stop.prevent="onLeave"
  >
    <GlassPlate />
    <header>
      <h2>{{ t('serverports.title', { host }) }}</h2>
      <DockerButton
        name="refresh-ports"
        icon="refresh"
        :label="t('serverports.refresh')"
        @click="read"
      />
      <DockerButton
        name="close-ports"
        icon="close"
        :label="t('serverports.closeList')"
        @click="onLeave"
      />
    </header>
    <PortsList :ports="ports" :listening="value" :failure="failure" />
    <PortNumberForm :listening="value ?? []" @open="(port) => ports.open(port)" />
    <p>{{ t('serverports.hint') }}</p>
  </div>
</template>

<style scoped>
/* It does not scroll, the list in it does: what scrolls cuts off its glass. */
.ports-popover {
  position: absolute;
  z-index: 7;
  right: 10px;
  bottom: calc(100% + 6px);
  display: flex;
  flex-direction: column;
  width: min(390px, calc(100% - 20px));
  max-height: min(520px, calc(100vh - 130px));
  border: 1px solid var(--field-border);
  border-radius: 12px;
  background: var(--surface);
  box-shadow: 0 12px 32px rgb(18 22 31 / 60%);
}

.ports-popover:focus {
  outline: none;
}

header {
  display: flex;
  align-items: center;
  padding: 8px 8px 0 14px;
}

h2 {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font: 600 14px / 1.4 var(--font-ui);
  text-overflow: ellipsis;
  white-space: nowrap;
}

p {
  padding: 0 14px 12px;
  color: var(--text-muted);
  font-size: 12px;
}
</style>
