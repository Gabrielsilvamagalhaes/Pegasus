<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useClaudeCodeStatus } from '../../composables/claudecode/useClaudeCodeStatus'
import type { ClaudeCodeService } from '../../services/claudecode/claudeCodeService'
import { useClaudeCodeStore } from '../../stores/claudecode/useClaudeCodeStore'
import ClaudeMark from '../icons/ClaudeMark.vue'

/** Whether Claude Code is connected, in one word beside its mark. */
const props = defineProps<{ service: ClaudeCodeService }>()

const { t } = useI18n()
const claudeCode = useClaudeCodeStore().registrationOf(props.service)
const { agentConnected } = claudeCode
const { state, needsAttention } = useClaudeCodeStatus(claudeCode)
const text = computed(() => {
  if (needsAttention.value) return t('claudecode.mark.attention')
  if (agentConnected.value) return t('claudecode.mark.connected')
  return t(state.value === 'registered' ? 'claudecode.mark.ready' : 'claudecode.mark.notSetUp')
})
</script>

<template>
  <span class="mark" :class="{ attention: needsAttention }" :title="t('claudecode.title')">
    <ClaudeMark :size="14" />
    <span class="said">{{ t('claudecode.title') }}</span>
    <span role="status">{{ text }}</span>
  </span>
</template>

<style scoped>
.mark {
  position: relative;
  display: flex;
  flex: none;
  gap: 8px;
  align-items: center;
  color: var(--text-muted);
  font-size: 12px;
}

.attention {
  color: var(--danger);
}

/* For a screen reader alone: the mark says it to everybody else. */
.said {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}
</style>
