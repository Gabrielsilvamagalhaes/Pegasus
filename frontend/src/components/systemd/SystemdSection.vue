<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDockerTab } from '../../composables/docker/useDockerTab'
import { systemdServiceKey } from '../../services/systemd/systemdService'
import { terminalClipboardKey } from '../../services/terminal/terminalClipboard'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { systemdWidthStorageKey } from '../../services/window/systemdWidthStorage'
import { systemdWidths, useSystemdPanelStore } from '../../stores/systemd/useSystemdPanelStore'
import SideFrame from '../window/SideFrame.vue'
import SystemdPanel from './SystemdPanel.vue'
import SystemdPlace from './SystemdPlace.vue'

/** The panel of the services beside the terminal, about the server of the tab in front. */

// Optional: a window built without the services shows no panel and still works.
const service = inject(systemdServiceKey, null)
const terminal = inject(terminalServiceKey, null)
const clipboard = inject(terminalClipboardKey, null)
const storage = inject(systemdWidthStorageKey, null)

const { t } = useI18n()
const panel = useSystemdPanelStore()
const tab = useDockerTab()
/** The log of a service is another session on the same server, which starts nothing over. */
const server = computed(
  () => tab.value && `${tab.value.user}@${tab.value.address}:${tab.value.port}`,
)
</script>

<template>
  <!-- Built when it is looked at: until then no server is asked for its services. -->
  <SideFrame
    v-if="panel.isOpen && service && terminal && clipboard"
    :title="t('systemd.title')"
    :width-label="t('systemd.width')"
    :panel="panel"
    :widths="systemdWidths"
    :storage="storage"
  >
    <SystemdPanel
      v-if="tab && server"
      :key="server"
      :tab="tab"
      :service="service"
      :terminal="terminal"
      :clipboard="clipboard"
      @close="panel.close()"
    />
    <SystemdPlace v-else @close="panel.close()" />
  </SideFrame>
</template>
