<script setup lang="ts">
import { type Component, nextTick, onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  type SettingsTab,
  settingsTabs,
  useSettingsStore,
} from '../../stores/settings/useSettingsStore'
import ClaudeCodeSection from '../claudecode/ClaudeCodeSection.vue'
import WindowIcon from '../icons/WindowIcon.vue'
import ShortcutSettings from '../shortcuts/ShortcutSettings.vue'
import AppearanceSettings from '../themes/AppearanceSettings.vue'
import PreferenceSettings from './PreferenceSettings.vue'

const contents: Record<SettingsTab, Component> = {
  agents: ClaudeCodeSection,
  preferences: PreferenceSettings,
  appearance: AppearanceSettings,
  shortcuts: ShortcutSettings,
}

const { t } = useI18n()
const settings = useSettingsStore()
const tabList = useTemplateRef<HTMLElement>('tabList')

function focusSelected(): void {
  tabList.value?.querySelector<HTMLElement>('[aria-selected="true"]')?.focus()
}

/** The arrow keys go from tab to tab, and Tab goes on to what the tab shows. */
async function onTabArrow(step: 1 | -1): Promise<void> {
  const count = settingsTabs.length
  const next = settingsTabs[(settingsTabs.indexOf(settings.tab) + step + count) % count]
  if (next) settings.tab = next
  await nextTick()
  focusSelected()
}

// Only the user opens the settings, and the terminal under them takes no keys.
onMounted(focusSelected)
</script>

<template>
  <section class="host-layer settings" :aria-label="t('settings.title')">
    <header>
      <div class="heading">
        <h1>{{ t('settings.title') }}</h1>
        <button
          type="button"
          class="icon"
          name="close-settings"
          :aria-label="t('settings.close')"
          :title="t('settings.close')"
          @click="settings.close()"
        >
          <WindowIcon name="close" />
        </button>
      </div>
      <div
        ref="tabList"
        class="tabs"
        data-glass-thumb="line"
        role="tablist"
        :aria-label="t('settings.title')"
        @keydown.right.prevent="onTabArrow(1)"
        @keydown.left.prevent="onTabArrow(-1)"
      >
        <button
          v-for="tab in settingsTabs"
          :id="`settings-tab-${tab}`"
          :key="tab"
          type="button"
          role="tab"
          :name="`settings-${tab}`"
          :aria-selected="settings.tab === tab"
          aria-controls="settings-panel"
          :tabindex="settings.tab === tab ? 0 : -1"
          @click="settings.tab = tab"
        >
          {{ t(`settings.tabs.${tab}`) }}
        </button>
      </div>
    </header>
    <div
      id="settings-panel"
      class="panel"
      role="tabpanel"
      :aria-labelledby="`settings-tab-${settings.tab}`"
    >
      <component :is="contents[settings.tab]" />
    </div>
  </section>
</template>

<style scoped>
/* Over the host editor, which comes before it with the same number. */
.settings {
  z-index: 30;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

header {
  flex: none;
  padding: 10px 24px 0;
  border-bottom: 1px solid var(--border);
}

.heading {
  display: flex;
  align-items: center;
  min-height: 36px;
}

h1 {
  flex: 1;
  font-size: 18px;
}

.tabs {
  display: flex;
  gap: 22px;
  margin-top: 4px;
}

.tabs button {
  padding: 0;
  border: 0;
  border-bottom: 2px solid transparent;
  border-radius: 0;
  background: transparent;
  color: var(--text-muted);
}

.tabs button[aria-selected="true"] {
  border-color: var(--you);
  color: var(--text);
}

.panel {
  flex: 1;
  min-height: 0;
  padding: 22px 24px 28px;
  overflow: auto;
}

/* So that what the toast covers can be scrolled out from under it. */
:global(body:has(.update-toast) #settings-panel) {
  padding-bottom: 220px;
}

.panel > :deep(*) {
  max-width: 680px;
}

/* The width of narrowWindow in useSidebarStore.ts. */
@media (max-width: 760px) {
  header,
  .panel {
    padding-right: 14px;
    padding-left: 14px;
  }
}
</style>
