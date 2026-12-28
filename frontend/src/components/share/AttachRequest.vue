<script setup lang="ts">
import { computed, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSeenToEnd } from '../../composables/approval/useSeenToEnd'
import { useAgentDescription } from '../../composables/share/useAgentDescription'
import { useAttachQuestion } from '../../composables/share/useAttachQuestion'
import { injectRequired } from '../../services/injectRequired'
import { shareServiceKey } from '../../services/share/shareService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { ApprovalRequest } from '../../types/approval/approval'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import ShareTerms from './ShareTerms.vue'

const props = defineProps<{ request: ApprovalRequest; shown: boolean }>()
/** Whether all of it was in view with a tab selected, and which one that is. */
const emit = defineEmits<{ read: [isRead: boolean, tab: TerminalSessionId] }>()

const { t } = useI18n()
const describe = useAgentDescription()
const store = useTabStore()
const anchor = props.request.sessionId
const service = injectRequired(shareServiceKey)
const { question, picked } = useAttachQuestion(service, anchor, () => props.shown)

/** Of this request alone: each tab can show one, and a browser has one choice for a name. */
const groupName = computed(() => `attach-tab-${props.request.id}`)
const host = computed(() => props.request.parts.map((part) => part.text).join(''))
/** The offered tabs that are still open, in the order of the tab bar. */
const offered = computed(() =>
  store.tabs.flatMap((tab, index) => {
    const found = question.value?.tabs.find(({ id }) => id === tab.sessionId)
    if (tab.endReason || !found) return []
    const target = t('tabs.bar.target', { ...tab })
    const key = tab.sessionId === anchor ? 'share.attach.here' : 'share.attach.tab'
    const name = t(key, { name: tab.label || target, target, position: index + 1 })
    return [{ id: found.id, name, state: t(`share.attach.${found.isBusy ? 'busy' : 'free'}`) }]
  }),
)
const isPickedOpen = computed(() => offered.value.some(({ id }) => id === picked.value))
const title = computed(() => {
  if (!offered.value.length) return t('share.attach.gone')
  const isOnly = question.value?.tabs.length === 1
  return t(isOnly ? 'share.attach.one' : 'share.attach.many', { host: host.value })
})
const seen = useSeenToEnd(useTemplateRef<HTMLElement>('box'), () => props.shown)
const isRead = computed(() => seen.value && isPickedOpen.value)
watch([isRead, picked], () => emit('read', isRead.value, picked.value))
</script>

<template>
  <div ref="box" class="request">
    <p v-if="question">{{ t('share.attach.from', { agent: describe(question.agent) }) }}</p>
    <p>{{ title }}</p>
    <label v-for="tab in offered" :key="tab.id">
      <input v-model="picked" type="radio" :name="groupName" :value="tab.id" />
      <span>{{ tab.name }} <strong>{{ tab.state }}</strong></span>
    </label>
    <ShareTerms />
  </div>
  <p v-if="!isRead && offered.length" class="unread">{{ t('share.attach.unread') }}</p>
</template>

<style scoped>
.request {
  display: grid;
  flex: 0 1 auto;
  gap: 8px;
  min-height: 3em;
  max-height: 45vh;
  padding: 8px;
  overflow: auto;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  overflow-wrap: anywhere;
}

label {
  display: flex;
  gap: 8px;
  align-items: baseline;
}

p {
  flex: none;
  margin: 0;
}

.unread {
  color: var(--text-muted);
}
</style>
