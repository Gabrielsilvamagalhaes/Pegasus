import { type ShallowRef, shallowRef, watch } from 'vue'
import type { AgentChangesService } from '../../services/agentchanges/agentChangesService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { FileComparison } from '../../types/linediff/lineDiff'

/** Where the difference of a file is read from, by its number. */
export type DifferenceSource = Pick<AgentChangesService, 'difference'>

/** What a change did to its file. Both are null until that is known. */
export interface ChangeDifference {
  comparison: Readonly<ShallowRef<FileComparison | null>>
  failure: Readonly<ShallowRef<CallFailure | null>>
}

/**
 * Reads the difference of the change that is shown.
 *
 * @example const { comparison } = useChangeDifference(service, () => props.change.id)
 */
export function useChangeDifference(
  service: DifferenceSource,
  shownId: () => number,
): ChangeDifference {
  const comparison = shallowRef<FileComparison | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  async function read(id: number): Promise<void> {
    comparison.value = null
    failure.value = null
    try {
      const found = await service.difference(id)
      if (shownId() === id) comparison.value = found
    } catch (error) {
      if (shownId() === id) failure.value = readCallFailure(error)
    }
  }
  watch(shownId, read, { immediate: true })
  return { comparison, failure }
}
