import type { LoadSqlEditor, SqlEditor, SqlEditorOptions } from '../sqlEditor'

/** A text of SQL without an editor. A test types with `write`, and sees it in the page. */
export class FakeSqlEditor implements SqlEditor {
  selected = ''
  isDisposed = false
  hasFocus = false

  constructor(
    readonly host: HTMLElement,
    readonly options: SqlEditorOptions,
  ) {
    host.textContent = options.text
  }

  write(text: string): void {
    this.host.textContent = text
    this.options.onChanged(text)
  }

  chosenText = () => this.selected || (this.host.textContent ?? '')
  show(text: string): void {
    this.host.textContent = text
  }
  focus(): void {
    this.hasFocus = true
  }
  followFont(): void {}
  dispose(): void {
    this.isDisposed = true
  }
}

/** Opens fakes and keeps them, the last one at the end. */
export function fakeSqlEditors(): { editors: FakeSqlEditor[]; load: LoadSqlEditor } {
  const editors: FakeSqlEditor[] = []
  const load: LoadSqlEditor = async () => (host, options) => {
    const editor = new FakeSqlEditor(host, options)
    editors.push(editor)
    return editor
  }
  return { editors, load }
}
