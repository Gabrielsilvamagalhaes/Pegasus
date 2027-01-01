import { type ComputedRef, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { viewOfKind } from '../../components/approval/approvalKinds'
import type { ApprovalRequest } from '../../types/approval/approval'
import { isRequestOfAgent } from '../chatagents/isRequestOfAgent'
import { useChatAgentName } from '../chatagents/useSessionAgentName'

/**
 * What a request asks, in one line that names the agent when there are several.
 *
 * @example const title = useRequestTitle(() => props.request)
 */
export function useRequestTitle(request: () => ApprovalRequest): ComputedRef<string> {
  const { t } = useI18n()
  const agentName = useChatAgentName((agent) => isRequestOfAgent(request(), agent))
  return computed(() => {
    const { kind, database } = request()
    const agent = agentName.value || t('approval.agent')
    return t(viewOfKind(kind)?.title ?? 'approval.unknownKind', { agent, name: database?.name })
  })
}
