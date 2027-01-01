import { expect, test } from 'vitest'
import type { CallFailure } from '../../../services/callFailure'
import { updateState } from '../../../services/update/__tests__/FakeUpdateService'
import type { UpdateState } from '../../../types/update/update'
import { type UpdateToastKind, updateToastOf } from '../updateToast'

const failed = (code: string): CallFailure => ({ code, detail: '', params: {} })
const offered = { available: '0.2.0' }

test.each<[Partial<UpdateState>, CallFailure | null, UpdateToastKind | null]>([
  [{}, null, null],
  [{}, failed('update.download'), null],
  [{ ...offered, updatable: false }, null, null],
  [offered, null, 'available'],
  [{ ...offered, phase: 'checking' }, null, 'available'],
  [{ ...offered, manualCommand: 'curl' }, null, 'manual'],
  [{ ...offered, phase: 'downloading' }, null, 'downloading'],
  [{ ...offered, phase: 'installing' }, null, 'installing'],
  [{ ...offered, phase: 'installed' }, failed('update.more_sessions'), 'installed'],
  [offered, failed('update.download'), 'failed'],
  [offered, failed('update.check'), 'available'],
  [offered, failed('update.setting_not_saved'), 'available'],
  [{ updated: true }, null, 'updated'],
  [{ ...offered, updated: true }, null, 'available'],
  [{ updated: true, updatable: false }, null, null],
])('with %o and the failure %o it says %s', (changes, failure, kind) => {
  expect(updateToastOf(updateState(changes), failure)).toBe(kind)
})
