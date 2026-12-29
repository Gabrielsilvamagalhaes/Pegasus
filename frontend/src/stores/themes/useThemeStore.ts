import { defineStore } from 'pinia'
import { type ComputedRef, computed, type ShallowRef, shallowRef } from 'vue'
import { builtInThemes, pegasusThemeId } from '../../services/themes/builtInThemes'
import type { SavedThemes, ThemeStorage } from '../../services/themes/themeStorage'
import type { Theme, ThemeId } from '../../types/themes/theme'

/** What an edited theme can change: all but which one it is. */
export type ThemeChange = Partial<Omit<Theme, 'id'>>

/** The theme of the window, those to choose from, and the one that is being edited. */
export interface ThemeStore {
  /** Those of Pegasus first, then those of the user. */
  themes: ComputedRef<readonly Theme[]>
  chosen: ComputedRef<Theme>
  /** What is not saved yet. It stays while the user looks at the rest of the window. */
  draft: ShallowRef<Theme | null>
  /** What the window looks like now: the draft, while there is one. */
  shown: ComputedRef<Theme>
  isOwn(id: ThemeId): boolean
  load(storage: ThemeStorage): void
  choose(storage: ThemeStorage, id: ThemeId): void
  /** Edits the chosen theme, or a copy called `copyName` of one that comes with Pegasus. */
  edit(copyName: string): void
  change(wanted: ThemeChange): void
  discard(): void
  /** Keeps the draft and uses it. */
  save(storage: ThemeStorage): void
  /** Deletes the edited theme of the user, and goes back to the one of Pegasus. */
  remove(storage: ThemeStorage): void
}

const pegasus = builtInThemes[0] as Theme

function draftActions(
  saved: ShallowRef<SavedThemes>,
  draft: ShallowRef<Theme | null>,
  keep: (storage: ThemeStorage, themes: SavedThemes) => void,
): Pick<ThemeStore, 'change' | 'discard' | 'save' | 'remove'> {
  const discard = () => {
    draft.value = null
  }
  return {
    discard,
    change: (wanted) => {
      if (draft.value) draft.value = { ...draft.value, ...wanted }
    },
    save: (storage) => {
      const edited = draft.value
      if (!edited) return
      const { own } = saved.value
      const isKnown = own.some(({ id }) => id === edited.id)
      const kept = isKnown ? own.map((t) => (t.id === edited.id ? edited : t)) : [...own, edited]
      keep(storage, { chosen: edited.id, own: kept })
      discard()
    },
    remove: (storage) => {
      const own = saved.value.own.filter(({ id }) => id !== draft.value?.id)
      keep(storage, { chosen: pegasusThemeId, own })
      discard()
    },
  }
}

/**
 * One theme for the whole window.
 *
 * @example useThemeStore().choose(storage, 'nord')
 */
export const useThemeStore = defineStore('themes', (): ThemeStore => {
  const saved = shallowRef<SavedThemes>({ chosen: pegasusThemeId, own: [] })
  const draft = shallowRef<Theme | null>(null)
  const themes = computed(() => [...builtInThemes, ...saved.value.own])
  const chosen = computed(() => themes.value.find((t) => t.id === saved.value.chosen) ?? pegasus)
  const isOwn = (id: ThemeId) => saved.value.own.some((theme) => theme.id === id)
  const keep = (storage: ThemeStorage, next: SavedThemes) => {
    saved.value = next
    storage.save(next)
  }
  return {
    themes,
    chosen,
    draft,
    shown: computed(() => draft.value ?? chosen.value),
    isOwn,
    load: (storage) => {
      saved.value = storage.load()
    },
    choose: (storage, id) => keep(storage, { ...saved.value, chosen: id }),
    edit: (copyName) => {
      const theme = chosen.value
      if (isOwn(theme.id)) draft.value = theme
      else draft.value = { ...theme, id: `own-${crypto.randomUUID()}`, name: copyName }
    },
    ...draftActions(saved, draft, keep),
  }
})
