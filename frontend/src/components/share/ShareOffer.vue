<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSharedTab } from '../../composables/share/useSharedTab'
import { injectRequired } from '../../services/injectRequired'
import { shareServiceKey } from '../../services/share/shareService'
import { takeoverServiceKey } from '../../services/takeover/takeoverService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import WindowIcon from '../icons/WindowIcon.vue'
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
  <!-- A click leaves the focus where it is, so no key typed next presses it again. -->
  <button
    v-if="canOffer"
    type="button"
    class="quiet small"
    name="share-tab"
    :title="t('share.offerHint')"
    @mousedown.prevent
    @click="isAsking = true"
  >
    <WindowIcon name="share" :size="15" />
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
