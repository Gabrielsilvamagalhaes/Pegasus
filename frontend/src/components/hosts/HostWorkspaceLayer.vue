<script setup lang="ts">
import { inject, watchEffect } from 'vue'
import { useHostLayerCover } from '../../composables/hosts/useHostLayerCover'
import { agentsMdServiceKey } from '../../services/agentsmd/agentsMdService'
import { editorKitKey } from '../../services/files/editorKit'
import { useAgentsMdStore } from '../../stores/agentsmd/useAgentsMdStore'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import { useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useSettingsStore } from '../../stores/settings/useSettingsStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import AgentsMdLayer from '../agentsmd/AgentsMdLayer.vue'
import HostEditor from './HostEditor.vue'
import HostSession from './HostSession.vue'

const store = useHostStore()
const credentials = useCredentialStore()
const entries = useSecretEntryStore()
const settings = useSettingsStore()
const tabs = useTabStore()
const agentsMd = useAgentsMdStore()
// Optional: a window built without them has no AGENTS.md and still works.
const agentsMdService = inject(agentsMdServiceKey, null)
const loadKit = inject(editorKitKey, null)
const isHostInFront = useHostLayerCover()

// A terminal under the editor, the settings, a prompt or a view must not take the keyboard.
watchEffect(() => {
  tabs.covered = isHostInFront.value || tabs.activeViewId !== null
})
</script>

<template>
  <HostSession
    :inert="
      settings.isOpen ||
      store.editing !== null ||
      agentsMd.opened !== null ||
      credentials.current !== null ||
      entries.covers
    "
  />
  <HostEditor
    v-if="store.editing"
    :inert="settings.isOpen || agentsMd.opened !== null"
    :key="store.editing.host?.id ?? JSON.stringify(store.editing.draft ?? 'new')"
    :host="store.editing.host"
    :draft="store.editing.draft"
    @close="store.closeEditor"
  />
  <AgentsMdLayer
    v-if="agentsMd.opened && agentsMdService && loadKit"
    :key="agentsMd.opened.id"
    :inert="settings.isOpen"
    :host="agentsMd.opened"
    :service="agentsMdService"
    :load-kit="loadKit"
  />
</template>

<!-- Not scoped: the layers cover the workspace region, which belongs to the window. -->
<style>
main[data-region='workspace'] {
  position: relative;
}

/* Above the z-indexes xterm uses inside the terminal underneath. */
.host-layer {
  position: absolute;
  z-index: 20;
  inset: 0;
  overflow: auto;
  background: var(--surface);
}

/* Over the new pane of a split alone, which its style says the place of. */
:is(.host-layer, .credential-layer).in-pane {
  right: auto;
  bottom: auto;

  & > :first-child {
    padding-top: 16px;
  }

  & h1 {
    font-size: 17px;
  }
}
</style>
