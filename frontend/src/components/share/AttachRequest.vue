<script setup lang="ts">
import { computed, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSeenToEnd } from '../../composables/approval/useSeenToEnd'
import { useAttachChoice } from '../../composables/share/useAttachChoice'
import { injectRequired } from '../../services/injectRequired'
import { shareServiceKey } from '../../services/share/shareService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { ApprovalRequest } from '../../types/approval/approval'
import ShareTerms from './ShareTerms.vue'

const props = defineProps<{ request: ApprovalRequest; shown: boolean }>()
/** Whether all of it was in view and the backend knows which tab it is about. */
const emit = defineEmits<{ read: [isRead: boolean] }>()

const { t } = useI18n()
const store = useTabStore()
const anchor = props.request.sessionId
const choice = useAttachChoice(injectRequired(shareServiceKey), anchor)
const { tabs, picked, isSettled } = choice

const host = computed(() => props.request.parts.map((part) => part.text).join(''))
/** The offered tabs that are still open, in the order of the tab bar. */
const offered = computed(() =>
  store.tabs.flatMap((tab, index) => {
    if (tab.endReason || !tabs.value.includes(tab.sessionId)) return []
    const name = tab.label || t('tabs.bar.target', { ...tab })
    const key = tab.sessionId === anchor ? 'share.attach.here' : 'share.attach.tab'
    return [{ id: tab.sessionId, text: t(key, { name, position: index + 1 }) }]
  }),
)
const isPickedOpen = computed(() => offered.value.some(({ id }) => id === picked.value))
const question = computed(() => {
  if (!offered.value.length) return t('share.attach.gone')
  return t(tabs.value.length > 1 ? 'share.attach.many' : 'share.attach.one', { host: host.value })
})
const seen = useSeenToEnd(useTemplateRef<HTMLElement>('box'), () => props.shown)
const isRead = computed(() => seen.value && isSettled.value && isPickedOpen.value)
watch(isRead, (read) => emit('read', read))
</script>

<template>
  <div ref="box" class="request">
    <p>{{ question }}</p>
    <label v-for="tab in offered" :key="tab.id">
      <input
        type="radio"
        name="attach-tab"
        :value="tab.id"
        :checked="tab.id === picked"
        @change="choice.pick(tab.id)"
      />
      {{ tab.text }}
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
