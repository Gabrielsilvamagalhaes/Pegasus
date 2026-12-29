import type { EditorShareStorage } from '../editorShareStorage'

/** Keeps the saved share in `saved`. */
export class FakeEditorShareStorage implements EditorShareStorage {
  saved: number | null = null

  load(): number | null {
    return this.saved
  }

  save(percent: number): void {
    this.saved = percent
  }
}
