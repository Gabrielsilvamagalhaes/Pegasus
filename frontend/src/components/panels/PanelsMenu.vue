<script setup lang="ts">
import { storeToRefs } from 'pinia'
import { computed, inject, nextTick, shallowRef, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { dockerServiceKey } from '../../services/docker/dockerService'
import { systemdServiceKey } from '../../services/systemd/systemdService'
import { useDockerPanelStore } from '../../stores/docker/useDockerPanelStore'
import { useSystemdPanelStore } from '../../stores/systemd/useSystemdPanelStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import { type SidePanel, useSidePanelStore } from '../../stores/window/useSidePanelStore'
import WindowIcon from '../icons/WindowIcon.vue'
import PlacedMenu, { type PlacedMenuItem } from '../window/PlacedMenu.vue'

/** Opens the chat, Docker or the services beside the terminal. One of them fits there. */

// Optional: a window built without a service offers no panel for it.
const docker = inject(dockerServiceKey, null)
const systemd = inject(systemdServiceKey, null)

/** As wide as the menu is in the styles, so that it ends where the button does. */
const menuWidth = 292

const { t } = useI18n()
const { shown } = storeToRefs(useSidePanelStore())
const chatPanel = useChatPanelStore()
const dockerPanel = useDockerPanelStore()
const systemdPanel = useSystemdPanelStore()
const button = useTemplateRef<HTMLButtonElement>('button')
const place = shallowRef<{ x: number; y: number } | null>(null)

const items = computed((): PlacedMenuItem[] => [
  { ...panelItem('chat', chatPanel.toggle), icon: 'chat' },
  ...(docker ? [{ ...panelItem('docker', dockerPanel.toggle), logo: 'docker' as const }] : []),
  ...(systemd ? [{ ...panelItem('services', systemdPanel.toggle), icon: 'server' as const }] : []),
])

function panelItem(panel: SidePanel, toggle: () => void): PlacedMenuItem {
  return {
    name: `toggle-${panel}`,
    text: t(`panels.${panel}.title`),
    detail: t(`panels.${panel}.detail`),
    isChecked: shown.value === panel,
    run: toggle,
  }
}

function onPanelsClick(): void {
  if (!button.value) return
  const { right, bottom } = button.value.getBoundingClientRect()
  place.value = { x: right - menuWidth, y: bottom + 4 }
}

// The focus comes back to what opened the chat, after a terminal that was brought to the
// front with it could take the keys: see useSessionReveal.ts. Another panel gives it back
// only if it had it.
watch(
  shown,
  async (now, before) => {
    if (now) return
    await nextTick()
    if (before === 'chat' || document.activeElement === document.body) button.value?.focus()
  },
  { flush: 'post' },
)
</script>

<template>
  <button
    ref="button"
    type="button"
    class="quiet toggle"
    :class="{ shown }"
    name="open-panels"
    data-glass="cap"
    aria-haspopup="menu"
    :aria-expanded="!!place"
    :aria-label="t('panels.title')"
    :title="t('panels.title')"
    @click="onPanelsClick"
  >
    <WindowIcon name="panelRight" :size="17" />
    <span class="word">{{ t('panels.title') }}</span>
    <WindowIcon class="word" name="chevronDown" :size="14" />
  </button>
  <div v-if="place" class="panels-menu">
    <PlacedMenu
      v-bind="place"
      :label="t('panels.title')"
      :close-label="t('panels.closeMenu')"
      close-name="close-panels-menu"
      :items="items"
      @close="place = null"
    />
  </div>
</template>

<style scoped>
.toggle {
  position: relative;
  gap: 7px;
  min-height: 28px;
  padding: 0 8px 0 10px;
}

.toggle[aria-expanded="true"],
.shown {
  background: var(--surface-selected);
}

/* The header moves the window, and the menu must not. */
.panels-menu {
  --wails-draggable: no-drag;

  position: absolute;
}

.panels-menu :deep(.menu) {
  width: 292px;
}

/* As in ActivityMenu.vue. */
@media (max-width: 1000px) {
  .toggle {
    width: 32px;
    padding: 0;
  }

  .word {
    display: none;
  }
}
</style>
