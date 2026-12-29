<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDockerTab } from '../../composables/docker/useDockerTab'
import { dockerServiceKey } from '../../services/docker/dockerService'
import { terminalClipboardKey } from '../../services/terminal/terminalClipboard'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useDockerPanelStore } from '../../stores/docker/useDockerPanelStore'
import DockerPanel from './DockerPanel.vue'
import DockerPlace from './DockerPlace.vue'

/** The panel of Docker beside the terminal, about the server of the tab in front. */

// Optional: a window built without the services shows no panel and still works.
const service = inject(dockerServiceKey, null)
const terminal = inject(terminalServiceKey, null)
const clipboard = inject(terminalClipboardKey, null)

const { t } = useI18n()
const panel = useDockerPanelStore()
const tab = useDockerTab()
/** A shell of a container is another session on the same server, which starts nothing over. */
const server = computed(
  () => tab.value && `${tab.value.user}@${tab.value.address}:${tab.value.port}`,
)
</script>

<template>
  <!-- Built when it is looked at: until then no server is asked for its containers. -->
  <aside
    v-if="panel.isOpen && service && terminal && clipboard"
    class="side-panel docker"
    :aria-label="t('docker.title')"
  >
    <div class="content">
      <DockerPanel
        v-if="tab && server"
        :key="server"
        :tab="tab"
        :service="service"
        :terminal="terminal"
        :clipboard="clipboard"
        @close="panel.close()"
      />
      <DockerPlace v-else @close="panel.close()" />
    </div>
  </aside>
</template>

<style scoped src="../window/sidePanel.css"></style>
<style scoped>
.docker {
  --side-width: 400px;
}
</style>
