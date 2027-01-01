import { type Ref, ref } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { SudoService } from '../../services/sudo/sudoService'
import type { HostId } from '../../types/hosts/host'
import type { CallHolder } from './sudoCalls'

/** What the user gave for a question about sudo. */
export interface TypedPassword {
  password: string
  /** The password goes to the keyring once sudo took it. */
  isKept: boolean
}

/** Sends what the user typed. */
export interface SudoAnswer {
  /** Whether the host is a saved one, which has a place in the keyring. */
  canKeep: () => boolean
  /** Why the keyring did not take the last password. */
  keyringFailure: Ref<CallFailure | null>
  /** Does not reject. */
  answer(holder: CallHolder, typed: TypedPassword): Promise<void>
}

/** These come from a call that sudo allowed, so the password was right. */
const afterSudo = ['files.changed', 'files.sudoers_mistake']

function wasTaken({ question, trouble }: CallHolder): boolean {
  return !question && (!trouble || afterSudo.includes(trouble.code))
}

/**
 * Answers the questions for the sudo password, and keeps in the keyring only a password
 * that sudo took. `service` is null in a window built without it.
 *
 * @example const { answer } = useSudoAnswer(service, () => tab.hostId); await answer(file, typed)
 */
export function useSudoAnswer(service: SudoService | null, hostId: () => HostId): SudoAnswer {
  const keyringFailure = ref<CallFailure | null>(null)
  const keep = async (password: string) => {
    try {
      await service?.savePassword(hostId(), password)
    } catch (error) {
      keyringFailure.value = readCallFailure(error)
    }
  }
  return {
    canKeep: () => service !== null && hostId() !== '',
    keyringFailure,
    answer: async (holder, { password, isKept }) => {
      keyringFailure.value = null
      await holder.question?.send(password)
      if (isKept && wasTaken(holder)) await keep(password)
    },
  }
}
