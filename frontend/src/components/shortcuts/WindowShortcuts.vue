<script setup lang="ts">
import { inject } from 'vue'
import { useTabClosing } from '../../composables/files/useTabClosing'
import { useWindowActions } from '../../composables/shortcuts/useWindowActions'
import { useWindowShortcuts } from '../../composables/shortcuts/useWindowShortcuts'
import { dockerServiceKey } from '../../services/docker/dockerService'
import { injectRequired } from '../../services/injectRequired'
import { shortcutStorageKey } from '../../services/shortcuts/shortcutStorage'
import { systemdServiceKey } from '../../services/systemd/systemdService'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'

/** Shows nothing. It is always there, and so are the shortcuts it listens for. */
useShortcutStore().load(injectRequired(shortcutStorageKey))
useWindowShortcuts(
  useWindowActions({
    closeTab: useTabClosing(injectRequired(terminalServiceKey)),
    hasDocker: inject(dockerServiceKey, null) !== null,
    hasServices: inject(systemdServiceKey, null) !== null,
  }),
)
</script>

<template>
  <!-- Nothing to see. -->
</template>
