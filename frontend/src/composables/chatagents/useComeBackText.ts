import { type ComputedRef, computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChatAgentsService } from '../../services/chatagents/chatAgentsService'
import { comesBack } from '../../services/lasttabs/comesBack'
import { useChatAgentsStore } from '../../stores/chatagents/useChatAgentsStore'
import { useChatReopeningStore } from '../../stores/chatagents/useChatReopeningStore'
import { useLastTabsStore } from '../../stores/lasttabs/useLastTabsStore'
import { useTabStore } from '../../stores/tabs/useTabStore'

/**
 * Says what comes back the next time Pegasus starts, of what is open now: the tabs, the
 * chat, both, or an empty text. Without the service there is no chat.
 *
 * @example const comeBackText = useComeBackText(service)
 */
export function useComeBackText(service: ChatAgentsService | null): ComputedRef<string> {
  const { t } = useI18n()
  const tabsChoice = useLastTabsStore()
  const tabs = useTabStore()
  const chatChoice = useChatReopeningStore()
  const status = service ? useChatAgentsStore().statusOf(service) : shallowRef(null)
  if (service) void chatChoice.load(service)

  const hasTabs = computed(() => tabsChoice.isOn && tabs.tabs.some(comesBack))
  const hasChat = computed(
    () => chatChoice.isOn === true && !!status.value?.agents.some(({ title }) => title !== ''),
  )
  return computed(() => {
    if (hasTabs.value) return t(hasChat.value ? 'lasttabs.comeBackWithChat' : 'lasttabs.comeBack')
    return hasChat.value ? t('chatagents.comesBack') : ''
  })
}
