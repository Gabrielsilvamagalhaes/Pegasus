<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useSharedTab } from '../../composables/share/useSharedTab'
import { injectRequired } from '../../services/injectRequired'
import { takeoverServiceKey } from '../../services/takeover/takeoverService'
import type { SessionTab } from '../../types/tabs/tab'

const props = defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
const isShared = useSharedTab(injectRequired(takeoverServiceKey), () => props.tab)
</script>

<template>
  <span v-if="isShared" class="badge shared-mark" :title="t('share.explanation')">
    {{ t('share.mark') }}
  </span>
</template>

<style scoped>
.shared-mark {
  color: var(--you);
}
</style>
