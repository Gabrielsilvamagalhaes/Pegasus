<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTabAccessStore } from '../../stores/share/useTabAccessStore'
import type { SessionTab } from '../../types/tabs/tab'
import WindowIcon from '../icons/WindowIcon.vue'
import TerminalBanner from '../takeover/TerminalBanner.vue'

const props = defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
const accesses = useTabAccessStore()
const isPrivate = computed(
  () => !props.tab.endReason && accesses.accessOf(props.tab.sessionId) === 'private',
)
</script>

<template>
  <TerminalBanner v-if="isPrivate" holder="user">
    <template #symbol><WindowIcon name="user" :size="17" /></template>
    <strong>{{ t('share.private.title') }}</strong> {{ t('share.private.detail') }}
  </TerminalBanner>
</template>
