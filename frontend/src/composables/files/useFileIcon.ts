import { type ComputedRef, computed, inject, watch } from 'vue'
import { fileIconSetKey } from '../../services/files/icons/fileIconSet'
import { fileIconStorageKey } from '../../services/files/icons/fileIconStorage'
import { isLightTheme } from '../../services/themes/themeTones'
import { useFileIconStore } from '../../stores/files/useFileIconStore'
import { useThemeStore } from '../../stores/themes/useThemeStore'
import type { FileIconSubject } from '../../types/files/fileIcon'

/**
 * The address of the icon in color for an entry. Null when the user wants line icons, and
 * until the icons are loaded.
 *
 * @example const address = useFileIcon(() => ({ name: 'main.go', kind: 'file', isUnfolded: false }))
 */
export function useFileIcon(subject: () => FileIconSubject): ComputedRef<string | null> {
  // Optional: a window built without them has line icons.
  const loadSet = inject(fileIconSetKey, null)
  const storage = inject(fileIconStorageKey, null)
  const icons = useFileIconStore()
  const themes = useThemeStore()
  if (storage) icons.load(storage)
  watch(
    () => icons.style,
    (style) => {
      if (style === 'material' && loadSet) void icons.need(loadSet)
    },
    { immediate: true },
  )
  return computed(() => {
    if (icons.style !== 'material' || !icons.set) return null
    return icons.set.addressOf(subject(), isLightTheme(themes.shown))
  })
}
