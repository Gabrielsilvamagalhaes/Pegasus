<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { longSize } from '../../services/files/fileSize'
import type { AttachmentRefusal } from '../../types/chat/attachment'
import WindowIcon from '../icons/WindowIcon.vue'

/** Says which files the message did not get, and why. */
const props = defineProps<{ refusals: readonly AttachmentRefusal[] }>()
const emit = defineEmits<{ dismiss: [] }>()

/** A whole folder can be dropped by mistake. */
const mostNamed = 3

const { t } = useI18n()
const named = computed(() => props.refusals.slice(0, mostNamed))
const more = computed(() => props.refusals.length - named.value.length)
const reasonOf = ({ reason, size }: AttachmentRefusal) =>
  t(`attachments.refusals.${reason}`, { size: longSize(size) })
</script>

<template>
  <div class="refusals" role="alert">
    <WindowIcon name="warning" class="sign" />
    <div class="words">
      <p v-for="(refusal, index) in named" :key="index">
        <strong>{{ t('attachments.refused', { name: refusal.name }) }}</strong>
        {{ reasonOf(refusal) }}
      </p>
      <p v-if="more">{{ t('attachments.refusedMore', more) }}</p>
    </div>
    <button
      type="button"
      class="icon"
      name="dismiss-refusals"
      :aria-label="t('attachments.dismiss')"
      :title="t('attachments.dismiss')"
      @click="emit('dismiss')"
    >
      <WindowIcon name="close" :size="14" />
    </button>
  </div>
</template>

<style scoped>
.refusals {
  display: flex;
  gap: 8px;
  align-items: start;
  max-height: 30vh;
  padding: 9px 6px 9px 12px;
  overflow-y: auto;
  border-bottom: 1px solid var(--border);
  border-radius: 9px 9px 0 0;
  background: var(--surface-approval);
}

.sign {
  margin-top: 1px;
  color: var(--agent);
}

.words {
  display: grid;
  flex: 1;
  gap: 6px;
  min-width: 0;
  overflow-wrap: anywhere;
}

strong {
  font-weight: 600;
}

.icon {
  width: 24px;
  min-height: 24px;
}
</style>
