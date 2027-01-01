<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ServerPorts } from '../../composables/serverports/useServerPorts'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import type { ServerPort } from '../../types/serverports/serverPort'
import ListeningPort from './ListeningPort.vue'
import OpenPortLine from './OpenPortLine.vue'
import PortTrouble from './PortTrouble.vue'

/** The open ports of a server and the ones to open. `listening` is null until it was read. */
const props = defineProps<{
  ports: ServerPorts
  listening: readonly ServerPort[] | null
  failure: CallFailure | null
}>()

const { t } = useI18n()
const textOf = useFailureText()
const closed = computed(() => props.listening?.filter((port) => !props.ports.openedOf(port)) ?? [])
const state = computed(() => {
  if (props.failure) return ''
  if (!props.listening) return t('serverports.reading')
  return closed.value.length ? '' : t('serverports.none')
})
</script>

<template>
  <div class="list">
    <PortTrouble
      v-for="{ port, failure: why } in ports.failures.value"
      :key="`${port.address} ${port.port}`"
      class="trouble"
      :port="port"
      :failure="why"
      @dismiss="ports.dismiss(port)"
    />
    <template v-if="ports.opened.value.length">
      <h3>{{ t('serverports.opened') }}</h3>
      <OpenPortLine
        v-for="port in ports.opened.value"
        :key="port.id"
        class="line"
        :port="port"
        :ports="ports"
      >
        <span class="what">
          <strong>{{ port.name || t('serverports.port') }}</strong>
          <span>{{ port.port }}</span>
        </span>
      </OpenPortLine>
    </template>
    <h3>{{ t('serverports.listening') }}</h3>
    <p v-if="failure" class="failure" role="alert">{{ textOf(failure) }}</p>
    <p v-if="state" role="status">{{ state }}</p>
    <ListeningPort
      v-for="port in closed"
      :key="`${port.address} ${port.port}`"
      :port="port"
      :opening="ports.isOpening(port)"
      @open="ports.open(port)"
    />
  </div>
</template>

<style scoped>
.list {
  flex: 1 1 auto;
  min-height: 0;
  padding-bottom: 6px;
  overflow-y: auto;
  overscroll-behavior: contain;
}

.trouble {
  margin: 8px 10px 4px;
}

h3 {
  margin: 0;
  padding: 10px 14px 4px;
  color: var(--text-muted);
  font: 600 12px / 1.4 var(--font-ui);
}

p {
  padding: 4px 14px;
}

p:not(.failure) {
  color: var(--text-muted);
}

.line {
  padding: 4px 10px 4px 14px;
}

.what {
  display: flex;
  gap: 8px;
  align-items: center;
  min-width: 0;
}

strong {
  overflow: hidden;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.what span {
  color: var(--text-muted);
  font: 400 12px / 1.4 var(--font-terminal);
}
</style>
