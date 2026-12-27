<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useTabApprovals } from '../../composables/approval/useTabApprovals'
import { approvalServiceKey } from '../../services/approval/approvalService'
import { injectRequired } from '../../services/injectRequired'
import type { SessionTab } from '../../types/tabs/tab'

const props = defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
const waiting = useTabApprovals(injectRequired(approvalServiceKey), () => props.tab)
</script>

<template>
  <span v-if="waiting.length" class="approval-mark" :title="t('approval.mark.explanation')">
    {{ t('approval.mark.text') }}
  </span>
</template>

<style scoped>
.approval-mark {
  padding: 0 6px;
  border-radius: 4px;
  background: var(--danger);
  color: var(--surface);
  font-size: 12px;
  font-weight: 600;
}
</style>
