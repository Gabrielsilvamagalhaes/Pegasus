<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ApprovalRequest } from '../../types/approval/approval'
import ApprovalText from '../approval/ApprovalText.vue'

const props = defineProps<{ request: ApprovalRequest; shown: boolean }>()
const emit = defineEmits<{ read: [isRead: boolean] }>()

const { t } = useI18n()
const isNotAlone = computed(() => props.request.reason.startsWith('sudo_not_alone'))
</script>

<template>
  <p class="effect">{{ t('sudo.approval.effect') }}</p>
  <ApprovalText :request="request" :shown="shown" @read="emit('read', $event)" />
  <p>{{ t(`sudo.approval.${isNotAlone ? 'typedByUser' : 'password'}`) }}</p>
  <p>{{ t('sudo.approval.ticket') }}</p>
</template>

<style scoped>
p {
  margin: 0;
  color: var(--text-muted);
}

.effect {
  color: var(--danger);
}
</style>
