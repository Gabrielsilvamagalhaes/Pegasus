import { type Ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { KeyAuthService } from '../../services/keyauth/keyAuthService'
import type { KeyFacts } from '../../types/keyauth/authentication'

/** What is known of the key file in the form, and how to choose another one. */
export interface KeyFileChoice {
  facts: ShallowRef<KeyFacts | null>
  failure: ShallowRef<CallFailure | null>
  /** Asks with the dialog of the system and looks at what was chosen. */
  choose(): Promise<void>
  /** Puts a path in the form and looks at it. */
  use(path: string): Promise<void>
  /** Looks at the path in the form. */
  check(): Promise<void>
  /** Drops what is said, because the path is being typed. */
  forget(): void
}

/**
 * Chooses the key file of a host and says at once whether Pegasus can use it. `changed`
 * runs when the path is replaced without typing.
 *
 * @example const { choose, facts } = useKeyFile(service, keyPath, form.noteChange)
 */
export function useKeyFile(
  service: KeyAuthService,
  keyPath: Ref<string>,
  changed: () => void,
): KeyFileChoice {
  const facts = shallowRef<KeyFacts | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  let latest = 0

  function forget(): void {
    latest += 1
    facts.value = null
    failure.value = null
  }

  // The path is an argument: a model of a component has its new value only later.
  async function look(path: string): Promise<void> {
    forget()
    if (!path.trim()) return
    const asked = latest
    try {
      const found = await service.checkFile(path)
      if (asked === latest) facts.value = found
    } catch (error) {
      if (asked === latest) failure.value = readCallFailure(error)
    }
  }

  async function use(path: string): Promise<void> {
    keyPath.value = path
    changed()
    await look(path)
  }

  async function choose(): Promise<void> {
    try {
      const chosen = await service.chooseFile()
      if (chosen) await use(chosen)
    } catch (error) {
      forget()
      failure.value = readCallFailure(error)
    }
  }

  return { facts, failure, choose, use, check: () => look(keyPath.value), forget }
}
