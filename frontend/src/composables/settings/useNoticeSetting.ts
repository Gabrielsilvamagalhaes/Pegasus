import { type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'

/** The part of a service that keeps whether the desktop tells of its news. */
export interface NoticeService {
  readNotices(): Promise<boolean>
  saveNotices(isEnabled: boolean): Promise<void>
}

/** Whether the desktop tells of something, as the settings show it. */
export interface NoticeSetting {
  /** What is saved, null until it is known. */
  isEnabled: ShallowRef<boolean | null>
  /** Why it could not be read or saved. */
  failure: ShallowRef<CallFailure | null>
  choose(isEnabled: boolean): Promise<void>
}

/**
 * Reads whether the desktop tells of something, and saves a change at once.
 *
 * @example const { isEnabled, choose } = useNoticeSetting(approvals)
 */
export function useNoticeSetting(service: NoticeService): NoticeSetting {
  const isEnabled = shallowRef<boolean | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  async function settle(call: () => Promise<void>): Promise<void> {
    failure.value = null
    try {
      await call()
      isEnabled.value = await service.readNotices()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }
  void settle(async () => {})
  return { isEnabled, failure, choose: (wanted) => settle(() => service.saveNotices(wanted)) }
}
