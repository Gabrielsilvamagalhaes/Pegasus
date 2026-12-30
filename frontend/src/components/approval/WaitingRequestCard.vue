<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSessionAgentName } from '../../composables/chatagents/useSessionAgentName'
import type { ApprovalRequest } from '../../types/approval/approval'
import type { SessionTab } from '../../types/tabs/tab'
import ApprovalText from './ApprovalText.vue'
import { viewOfKind } from './approvalKinds'

/** One request that waits, as its prompt shows it, with the way there. */
const props = defineProps<{ request: ApprovalRequest; tab: SessionTab }>()
const emit = defineEmits<{ show: [] }>()

const { t } = useI18n()
const view = computed(() => viewOfKind(props.request.kind))
const agentName = useSessionAgentName(() => props.request.sessionId)
const title = computed(() =>
  t(view.value?.title ?? 'approval.unknownKind', {
    agent: agentName.value || t('approval.agent'),
  }),
)
const name = computed(() => props.tab.label || t('tabs.bar.target', { ...props.tab }))
</script>

<template>
  <article :data-request="request.id">
    <div class="heading">
      <h2>{{ name }}</h2>
      <p>{{ title }}</p>
      <button
        type="button"
        class="small"
        name="show-approval"
        :aria-label="t('approval.overview.showNamed', { name })"
        @click="emit('show')"
      >
        {{ t('approval.overview.show') }}
      </button>
    </div>
    <component :is="view?.body ?? ApprovalText" :request="request" :shown="true" />
  </article>
</template>

<style scoped>
article {
  --text-muted: var(--text-approval);

  display: grid;
  gap: 10px;
  min-width: 0;
  padding: 14px 16px 16px;
  border: 1px solid var(--agent);
  border-radius: 10px;
  background: var(--surface-approval);
}

.heading {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  align-items: center;
}

.heading p {
  flex: 1 1 160px;
  color: var(--text-muted);
}

article :deep(pre) {
  min-height: 0;
  border-color: var(--border);
  font-size: 13px;
  font-weight: 400;
}

/* It asks to scroll before approving, which is done in the terminal. */
article :deep(.unread) {
  display: none;
}
</style>
