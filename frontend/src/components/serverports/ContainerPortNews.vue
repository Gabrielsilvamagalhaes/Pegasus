<script setup lang="ts">
import { computed } from 'vue'
import type { ServerPorts } from '../../composables/serverports/useServerPorts'
import type { Container } from '../../types/docker/docker'
import OpenPortLine from './OpenPortLine.vue'
import PortTrouble from './PortTrouble.vue'

/** Under a container: where its ports are on this computer, and why one did not open. */
const props = defineProps<{ container: Container; ports: ServerPorts }>()

const news = computed(() =>
  props.container.published.flatMap(({ port, address }) => {
    const wanted = { port, address, name: props.container.name }
    const [opened, failure] = [props.ports.openedOf(wanted), props.ports.failureOf(wanted)]
    return opened || failure ? [{ wanted, opened, failure }] : []
  }),
)
</script>

<template>
  <div v-if="news.length" class="news">
    <template v-for="{ wanted, opened, failure } in news" :key="`${wanted.address} ${wanted.port}`">
      <PortTrouble
        v-if="failure"
        :port="wanted"
        :failure="failure"
        container
        @dismiss="ports.dismiss(wanted)"
      />
      <OpenPortLine v-if="opened" class="strip" role="status" :port="opened" :ports="ports" />
    </template>
  </div>
</template>

<style scoped>
.news {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 6px;
  margin: 0 6px 8px 24px;
}

.strip {
  padding: 4px 4px 4px 11px;
  border-radius: 8px;
  background: var(--surface-raised);
}
</style>
