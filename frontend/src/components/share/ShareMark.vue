<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSharedTab } from '../../composables/share/useSharedTab'
import { injectRequired } from '../../services/injectRequired'
import { shareServiceKey } from '../../services/share/shareService'
import { takeoverServiceKey } from '../../services/takeover/takeoverService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import ShareDialog from './ShareDialog.vue'

const props = defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
const service = injectRequired(shareServiceKey)
const tabs = useTabStore()
const isShared = useSharedTab(injectRequired(takeoverServiceKey), () => props.tab)
const isAsking = ref(false)
/** Only for the tab on screen, so that nobody shares one they do not see. */
const canOffer = computed(
  () =>
    props.tab.opener === 'user' &&
    !props.tab.endReason &&
    !isShared.value &&
    tabs.activeTabId === props.tab.tabId,
)
// A question that left with its session must not come back by itself with the next.
watch(canOffer, (isOffered) => {
  if (!isOffered) isAsking.value = false
})
</script>

<template>
  <span v-if="isShared" class="shared-mark" :title="t('share.explanation')">
    {{ t('share.mark') }}
  </span>
  <!-- A click leaves the focus where it is, so no key typed next presses it again. -->
  <button
    v-else-if="canOffer"
    type="button"
    name="share-tab"
    :title="t('share.offerHint')"
    @mousedown.prevent
    @click="isAsking = true"
  >
    {{ t('share.offer') }}
  </button>
  <!-- Keyed: what was asked about one session is not for the next one of the tab. -->
  <ShareDialog
    v-if="isAsking && canOffer"
    :key="tab.sessionId"
    :tab="tab"
    :service="service"
    @close="isAsking = false"
  />
</template>

<style scoped>
.shared-mark {
  padding: 0 6px;
  border: 2px solid var(--accent);
  border-radius: 4px;
  color: var(--accent);
  font-size: 12px;
  font-weight: 600;
}

button {
  padding: 1px 8px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background: transparent;
  font-size: 12px;
}
</style>
