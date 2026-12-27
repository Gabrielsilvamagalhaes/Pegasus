<script setup lang="ts">
import { inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAgentTabClosing } from '../../composables/agenttab/useAgentTabClosing'
import { agentTabServiceKey } from '../../services/agenttab/agentTabService'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import type { SessionTab } from '../../types/tabs/tab'

const props = defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
const terminal = injectRequired(terminalServiceKey)
// Optional, unlike other services: this mark is part of every tab bar, and one
// mounted by itself, as other features' tests do, has no agent.
const agentTabs = inject(agentTabServiceKey, null)
if (agentTabs) useAgentTabClosing(agentTabs, terminal, () => props.tab)
</script>

<template>
  <span v-if="tab.opener === 'agent'" class="agent-mark" :title="t('agenttab.explanation')">
    {{ t('agenttab.mark') }}
  </span>
</template>

<style scoped>
.agent-mark {
  padding: 0 6px;
  border-radius: 4px;
  background: var(--accent);
  color: var(--accent-text);
  font-size: 12px;
  font-weight: 600;
}
</style>
