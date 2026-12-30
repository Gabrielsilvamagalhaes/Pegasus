import { useI18n } from 'vue-i18n'
import { readCallFailure } from '../../services/callFailure'
import { injectRequired } from '../../services/injectRequired'
import { terminalClipboardKey } from '../../services/terminal/terminalClipboard'
import type { DatabaseLink } from '../../types/database/document'
import { useFailureText } from '../useFailureText'

/** Work whose outcome shows in the bar of a connection. */
export interface NoticedWork {
  /** `work` returns what to say once it is done. */
  noted(work: () => Promise<string>): Promise<void>
  copyText(text: string): Promise<void>
}

/**
 * Runs work and says in the bar of the connection how it went.
 *
 * @example const { noted } = useNoticedWork(link); await noted(async () => t('database.structure.copied'))
 */
export function useNoticedWork(link: DatabaseLink): NoticedWork {
  const { t } = useI18n()
  const textOf = useFailureText()
  const clipboard = injectRequired(terminalClipboardKey)
  const noted: NoticedWork['noted'] = async (work) => {
    link.notice = ''
    try {
      link.notice = await work()
    } catch (error) {
      link.notice = textOf(readCallFailure(error))
    }
  }
  return {
    noted,
    copyText: (text) =>
      noted(async () => {
        await clipboard.write(text)
        return t('database.structure.copied')
      }),
  }
}
