import type { CallFailure } from '../../services/callFailure'
import type { UpdateState } from '../../types/update/update'

/** What the toast about an update can say. */
export type UpdateToastKind =
  'available' | 'manual' | 'downloading' | 'installing' | 'installed' | 'failed' | 'updated'

/** Failures of the settings, where they show. The update itself went on. */
const elsewhere = ['update.check', 'update.setting_not_saved']

/**
 * Chooses what the toast says, or null while there is nothing to tell.
 *
 * @example updateToastOf({ ...state, available: '0.5.0' }, null) // 'available'
 */
export function updateToastOf(
  { updatable, phase, available, manualCommand, updated }: UpdateState,
  failure: CallFailure | null,
): UpdateToastKind | null {
  if (!updatable) return null
  // What can be done now comes before what was done.
  if (!available) return updated ? 'updated' : null
  if (phase === 'downloading' || phase === 'installing' || phase === 'installed') return phase
  if (failure && !elsewhere.includes(failure.code)) return 'failed'
  return manualCommand ? 'manual' : 'available'
}
