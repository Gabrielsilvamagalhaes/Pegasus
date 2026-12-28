<script setup lang="ts">
import { watchEffect } from 'vue'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import { useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import HostEditor from './HostEditor.vue'
import HostSession from './HostSession.vue'

const store = useHostStore()
const credentials = useCredentialStore()
const entries = useSecretEntryStore()
const tabs = useTabStore()

// A terminal under the editor or a prompt must not take the keyboard.
watchEffect(() => {
  const coveredByHost = store.editing !== null || store.requested !== null
  tabs.covered = coveredByHost || credentials.current !== null || entries.covers
})
</script>

<template>
  <HostSession :inert="store.editing !== null || credentials.current !== null || entries.covers" />
  <HostEditor
    v-if="store.editing"
    :key="store.editing.host?.id ?? JSON.stringify(store.editing.draft ?? 'new')"
    :host="store.editing.host"
    :draft="store.editing.draft"
    @close="store.closeEditor"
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
</style>
