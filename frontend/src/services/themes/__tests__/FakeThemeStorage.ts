import { pegasusThemeId } from '../builtInThemes'
import type { SavedThemes, ThemeStorage } from '../themeStorage'

/** Keeps the themes in `saved`. */
export class FakeThemeStorage implements ThemeStorage {
  saved: SavedThemes = { chosen: pegasusThemeId, own: [] }

  load(): SavedThemes {
    return this.saved
  }

  save(themes: SavedThemes): void {
    this.saved = themes
  }
}
