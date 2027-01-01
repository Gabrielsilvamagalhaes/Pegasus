<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ServerPorts } from '../../composables/serverports/useServerPorts'
import type { Container } from '../../types/docker/docker'
import PortLink from './PortLink.vue'

/** The ports of a container that runs, where each one a browser may open is a link. */
const props = defineProps<{ container: Container; ports: ServerPorts }>()

const { t } = useI18n()
const links = computed(() =>
  props.container.published.map(({ text, port, address }) => {
    const wanted = { port, address, name: props.container.name }
    return { text, wanted, isOpening: props.ports.isOpening(wanted) }
  }),
)
/** What no tunnel carries, such as UDP. */
const rest = computed(() => props.container.ports.filter((port) => !port.endsWith('/tcp')))
</script>

<template>
  <div class="ports">
    <template v-for="{ text, wanted, isOpening } in links" :key="text">
      <span v-if="isOpening" class="plain" role="status">
        {{ t('serverports.opening', { port: wanted.port }) }}
      </span>
      <PortLink
        v-else
        name="open-container-port"
        :text="text"
        :label="t('serverports.openOf', { port: wanted.port, name: wanted.name })"
        @click="ports.open(wanted)"
      />
    </template>
    <span v-if="rest.length" class="plain">{{ rest.join(', ') }}</span>
  </div>
</template>

<style scoped>
.ports {
  display: flex;
  flex-wrap: wrap;
  min-width: 0;
  padding: 0 0 5px 19px;
}

.plain {
  padding: 0 5px;
  color: var(--text-muted);
  font: 400 12px / 24px var(--font-terminal);
}
</style>
