import type {
  EditorBuffer,
  EditorKit,
  EditorPhrases,
  EditorScreen,
  LoadEditorKit,
  TextDifference,
  TextToSave,
} from '../editorKit'

/** A text without an editor. A test types with `write`. */
export class FakeEditorBuffer implements EditorBuffer {
  private saved: string
  private listeners = new Set<() => void>()

  constructor(
    readonly path: string,
    public text: string,
  ) {
    this.saved = text
  }

  isChanged = () => this.text !== this.saved

  toSave(): TextToSave {
    const { text } = this
    return {
      text,
      saved: () => {
        this.saved = text
        this.tell()
      },
    }
  }

  load(text: string): void {
    this.saved = text
    this.write(text)
  }

  write(text: string): void {
    this.text = text
    this.tell()
  }

  onChanged(listener: () => void): () => void {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  private tell(): void {
    for (const listener of this.listeners) listener()
  }
}

/** Keeps what is on screen. `load` is the loader to provide. */
export class FakeEditorKit implements EditorKit {
  buffers: FakeEditorBuffer[] = []
  shown: EditorBuffer | null = null
  label = ''
  fontsFollowed = 0
  /** The line the cursor was sent to. */
  line = 0
  focused = 0
  difference: TextDifference | null = null
  phrases: EditorPhrases = {}
  /** Plays Ctrl+S. */
  save = () => {}

  load: LoadEditorKit = async (phrases) => {
    this.phrases = phrases
    return this
  }

  createBuffer(path: string, text: string): FakeEditorBuffer {
    const buffer = new FakeEditorBuffer(path, text)
    this.buffers.push(buffer)
    return buffer
  }

  openScreen(_: HTMLElement, { onSave }: { onSave(): void }): EditorScreen {
    this.save = onSave
    return {
      show: (buffer, label) => {
        this.shown = buffer
        this.label = label
      },
      focus: () => {
        this.focused++
      },
      goToLine: (line) => {
        this.line = line
      },
      followFont: () => {
        this.fontsFollowed++
      },
      dispose: () => {
        this.shown = null
      },
    }
  }

  showDifference(_: HTMLElement, difference: TextDifference): () => void {
    this.difference = difference
    return () => {
      this.difference = null
    }
  }

  /** Types into the text of a file. */
  write(path: string, text: string): void {
    this.buffers.findLast((buffer) => buffer.path === path)?.write(text)
  }
}
