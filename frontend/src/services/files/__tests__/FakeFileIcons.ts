import type { FileIconStyle, FileIconSubject } from '../../../types/files/fileIcon'
import type { FileIconSet } from '../icons/fileIconSet'
import { defaultFileIconStyle, type FileIconStorage } from '../icons/fileIconStorage'

/** An icon set whose addresses tell what was asked. Set `failure` to have it not load. */
export class FakeFileIconSet implements FileIconSet {
  failure: Error | null = null

  readonly load = async (): Promise<FileIconSet> => {
    if (this.failure) throw this.failure
    return this
  }

  addressOf({ name, kind, isUnfolded }: FileIconSubject, isOnLight: boolean): string {
    return `icon:${kind}/${name}${isUnfolded ? '/open' : ''}${isOnLight ? '/light' : ''}`
  }
}

/** Keeps the choice in `saved`. */
export class FakeFileIconStorage implements FileIconStorage {
  saved: FileIconStyle = defaultFileIconStyle

  load(): FileIconStyle {
    return this.saved
  }

  save(style: FileIconStyle): void {
    this.saved = style
  }
}
