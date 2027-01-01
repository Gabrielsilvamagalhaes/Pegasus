import { type ComputedRef, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CallFailure } from '../../services/callFailure'
import { nameOf } from '../../services/files/filePath'
import { longSize } from '../../services/files/fileSize'
import { type FileTroubleKind, troubleKindOf } from '../../services/files/fileTrouble'
import { shownText } from '../../services/files/shownText'
import type { OpenFile } from '../../types/files/openFile'
import { useFilesFailureText } from './useFilesFailureText'

/** The words about the trouble of a file. */
export interface TroubleText {
  kind: FileTroubleKind
  title: string
  text: string
  /** What a program on the server said, empty for none. */
  output: string
  /** The line with the mistake, empty for none. */
  line: string
}

/** These have a text of their own for when nobody knows who owns the file or what line it is. */
function variantOf(kind: FileTroubleKind, { owner, line }: CallFailure['params']): string {
  if (kind === 'notWritable' || kind === 'closed') return owner ? 'owned' : 'unknown'
  if (kind === 'sudoersMistake') return line ? 'inLine' : 'title'
  return ''
}

/**
 * Says why a file was not opened or saved. `user` is who the session is logged in as.
 *
 * @example const trouble = useTroubleText(() => props.file, () => props.user)
 */
export function useTroubleText(
  file: () => OpenFile,
  user: () => string,
): ComputedRef<TroubleText | null> {
  const { t } = useI18n()
  const textOf = useFilesFailureText()
  function write(kind: FileTroubleKind, trouble: CallFailure): TroubleText {
    const { size = '0', owner = '', line = '', output = '' } = trouble.params
    const reason = textOf(trouble)
    const variant = variantOf(kind, trouble.params)
    const name = shownText(nameOf(file().path))
    const shown = { name, user: user(), owner: shownText(owner), line, reason }
    const say = (key: string) =>
      t(`files.trouble.${kind}.${key}`, { ...shown, size: longSize(Number(size)) })
    const isOwned = kind === 'notWritable' || kind === 'closed'
    const isPlain = kind === 'notOpened' || kind === 'notRead'
    return {
      kind,
      title: say(kind === 'sudoersMistake' ? variant : 'title'),
      text: isPlain ? reason : say(isOwned ? variant : 'text'),
      output: output.split('\n').map(shownText).join('\n'),
      line,
    }
  }
  return computed(() => {
    const kind = troubleKindOf(file())
    const { trouble } = file()
    return kind && trouble && write(kind, trouble)
  })
}
