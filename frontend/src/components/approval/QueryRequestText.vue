<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ApprovalRequest } from '../../types/approval/approval'
import SqlColours from '../database/SqlColours.vue'
import ApprovalText from './ApprovalText.vue'

/** A query, where it runs and what the agent gets to see by it. */
const props = defineProps<{ request: ApprovalRequest; shown: boolean }>()
const emit = defineEmits<{ read: [isRead: boolean] }>()

const { t } = useI18n()
const place = computed(() => {
  const { database } = props.request
  if (!database) return ''
  return t(`approval.database.${database.database ? 'onServer' : 'onServerAll'}`, { ...database })
})
</script>

<template>
  <p v-if="place" data-field="place">{{ place }}</p>
  <ApprovalText :request="request" :shown="shown" @read="emit('read', $event)">
    <template #plain="{ text }"><SqlColours :text="text" /></template>
  </ApprovalText>
  <p data-field="effect">{{ t('approval.database.effect') }}</p>
</template>

<style scoped>
p {
  flex: none;
  color: var(--text-muted);
}
</style>
