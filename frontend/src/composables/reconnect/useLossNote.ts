import { useI18n } from 'vue-i18n'
import type { DescribeLoss } from '../../services/terminal/resume/resumeTerminal'
import type { ResumedTerminal } from '../../types/tabs/tab'

const clock = { hour: '2-digit', minute: '2-digit' } as const

/** More than this of a command says nothing more. */
const longestCommand = 80

const timeOf = (at: number) => new Date(at).toLocaleTimeString(undefined, clock)

const shortCommand = (command: string) =>
  command.length > longestCommand ? `${command.slice(0, longestCommand)}…` : command

/**
 * Returns what a terminal says between a lost session and the one after it.
 *
 * @example const noteOf = useLossNote(() => props.resumed); noteOf({ command: 'make' })
 */
export function useLossNote(resumed: () => ResumedTerminal | undefined): DescribeLoss {
  const { t } = useI18n()
  return (running) => {
    const moments = resumed()
    if (!moments) return []
    const [lost, back] = [timeOf(moments.lostAt), timeOf(moments.backAt)]
    const note = t('reconnect.note.back', { lost, back })
    if (!running) return [note]
    const command = shortCommand(running.command)
    return [note, command ? t('reconnect.note.cut', { command }) : t('reconnect.note.cutUnknown')]
  }
}
