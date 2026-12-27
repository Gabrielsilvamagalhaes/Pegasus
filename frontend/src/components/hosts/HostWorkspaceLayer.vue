<script setup lang="ts">
import { watchEffect } from 'vue'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import HostEditor from './HostEditor.vue'
import HostSession from './HostSession.vue'

const store = useHostStore()
const tabs = useTabStore()

// A terminal under the editor or the prompt must not take the keyboard.
watchEffect(() => {
  tabs.covered = store.editing !== null || store.requested !== null
})
</script>

<template>
  <HostSession :inert="store.editing !== null" />
  <HostEditor
    v-if="store.editing"
    :key="store.editing.host?.id ?? 'new'"
    :host="store.editing.host"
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
