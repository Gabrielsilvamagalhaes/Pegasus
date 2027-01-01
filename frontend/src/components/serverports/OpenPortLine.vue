<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { openPortAddress, openPortNotes } from '../../composables/serverports/openPortAddress'
import type { ServerPorts } from '../../composables/serverports/useServerPorts'
import { terminalClipboardKey } from '../../services/terminal/terminalClipboard'
import type { OpenPort } from '../../types/serverports/serverPort'
import DockerButton from '../docker/DockerButton.vue'
import PortLink from './PortLink.vue'

/** Where an open port is on this computer. The slot is what it is, over the address. */
const props = defineProps<{ port: OpenPort; ports: ServerPorts }>()

const clipboard = inject(terminalClipboardKey, null)
const { t } = useI18n()
const address = computed(() => openPortAddress(props.port))
const note = computed(() =>
  openPortNotes(props.port)
    .map((name) => t(`serverports.note.${name}`, { ...props.port }))
    .join(' '),
)
</script>

<template>
  <div class="open-port" :data-open-port="port.port">
    <div class="place">
      <slot />
      <div class="address">
        <span class="dot" aria-hidden="true" />
        <PortLink
          v-if="port.scheme"
          name="open-port-page"
          :text="address"
          :label="t('serverports.openPage', { address })"
          @click="ports.open(port)"
        />
        <span v-else class="plain">{{ address }}</span>
      </div>
    </div>
    <DockerButton
      v-if="clipboard"
      name="copy-port-address"
      icon="copy"
      :label="t('serverports.copy')"
      @click="clipboard.write(address)"
    />
    <button
      type="button"
      class="small"
      name="close-port"
      :aria-label="t('serverports.closeOf', { port: port.port })"
      @click="ports.close(port)"
    >
      {{ t('serverports.close') }}
    </button>
    <p v-if="note">{{ note }}</p>
  </div>
</template>

<style scoped>
.open-port {
  --port-link: var(--text);

  display: flex;
  flex-wrap: wrap;
  gap: 2px 4px;
  align-items: center;
}

.place {
  display: grid;
  flex: 1;
  grid-template-columns: minmax(0, 1fr);
  /* The port is at the end of the address: the buttons go below it before it is cut off. */
  min-width: min(196px, 100%);
}

.address {
  display: flex;
  align-items: center;
  min-width: 0;
}

.dot {
  flex: none;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--success);
}

.plain {
  overflow: hidden;
  padding: 0 5px;
  font: 400 12px / 24px var(--font-terminal);
  text-overflow: ellipsis;
  white-space: nowrap;
  user-select: text;
}

p {
  flex: 1 0 100%;
  padding-bottom: 4px;
  color: var(--text-muted);
  font-size: 12px;
}
</style>
