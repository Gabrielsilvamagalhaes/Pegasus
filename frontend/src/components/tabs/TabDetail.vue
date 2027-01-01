<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useWaitingState } from '../../composables/lasttabs/useWaitingState'
import { programFeature } from '../../composables/tabs/programFeature'
import { shortDirectory } from '../../composables/tabs/shortDirectory'
import { useOwnTabName } from '../../composables/tabs/useTabName'
import { useLostTabStore } from '../../stores/reconnect/useLostTabStore'
import { useSessionDirectoryStore } from '../../stores/terminal/useSessionDirectoryStore'
import type { SessionTab } from '../../types/tabs/tab'

const props = defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
const directories = useSessionDirectoryStore()
const losses = useLostTabStore()
const waitingStateOf = useWaitingState()
const ownNameOf = useOwnTabName()
const state = computed(() => {
  if (props.tab.waiting) return t(`lasttabs.state.${waitingStateOf(props.tab.tabId)}`)
  const shown = losses.shownOf(props.tab.tabId)
  if (shown) {
    return t(`reconnect.detail.${shown}`, { seconds: losses.secondsLeft(props.tab.tabId) })
  }
  if (props.tab.endReason) return t(`tabs.ended.${props.tab.endReason}`)
  const { program, label, address } = props.tab
  if (program) {
    return t(`${programFeature(program)}.tab.${program.kind}`, { host: label || address })
  }
  const directory = directories.directoryOf(props.tab.sessionId)
  if (directory) return shortDirectory(directory)
  // A tab without a name has the target for its title.
  return props.tab.label ? t('tabs.bar.target', { ...props.tab }) : ''
})
// A name of the user must not hide which server this is.
const detail = computed(() =>
  props.tab.customName ? `${ownNameOf(props.tab)} ${state.value}`.trim() : state.value,
)
</script>

<template>
  <span v-if="detail" class="detail">{{ detail }}</span>
</template>

<style scoped>
.detail {
  max-width: 100%;
  overflow: hidden;
  color: var(--text-muted);
  font: 400 12px / 1.4 var(--font-terminal);
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
