import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'

/** The parts of the settings, in the order of their tabs. */
export const settingsTabs = ['agents', 'preferences', 'appearance', 'shortcuts'] as const

/** One of `settingsTabs`. */
export type SettingsTab = (typeof settingsTabs)[number]

/** Whether the settings are over the terminal, and which part of them. */
export interface SettingsStore {
  isOpen: Ref<boolean>
  tab: Ref<SettingsTab>
  /** Opens a part, or the one that was open last. */
  open(tab?: SettingsTab): void
  close(): void
}

/**
 * The settings of Pegasus, for whatever opens them.
 *
 * @example useSettingsStore().open('shortcuts')
 */
export const useSettingsStore = defineStore('settings', (): SettingsStore => {
  const isOpen = ref(false)
  const tab = ref<SettingsTab>('agents')
  return {
    isOpen,
    tab,
    open: (wanted = tab.value) => {
      tab.value = wanted
      isOpen.value = true
    },
    close: () => {
      isOpen.value = false
    },
  }
})
