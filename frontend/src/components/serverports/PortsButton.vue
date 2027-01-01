<script setup lang="ts">
import { computed, inject, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePopoverDismissal } from '../../composables/serverports/usePopoverDismissal'
import { useServerPorts } from '../../composables/serverports/useServerPorts'
import { injectRequired } from '../../services/injectRequired'
import { serverPortsServiceKey } from '../../services/serverports/serverPortsService'
import { linkOpenerKey } from '../../services/window/linkOpener'
import type { SessionTab } from '../../types/tabs/tab'
import WindowIcon from '../icons/WindowIcon.vue'
import PortsPopover from './PortsPopover.vue'

/** Shows how many ports of the server of a tab are open here, and the list of them. */
const props = defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
const service = injectRequired(serverPortsServiceKey)
const ports = useServerPorts(service, inject(linkOpenerKey, null), () => props.tab.sessionId)
const count = computed(() => ports.opened.value.length)
const label = computed(() => t('serverports.button', { count: count.value }, count.value))
const isShown = ref(false)
const root = useTemplateRef<HTMLElement>('root')
usePopoverDismissal(root, () => {
  isShown.value = false
})
</script>

<template>
  <div v-if="!tab.endReason" ref="root" class="server-ports">
    <!-- The focus stays in the terminal, where it returns when the list closes. -->
    <button
      type="button"
      class="quiet small"
      name="server-ports"
      aria-haspopup="dialog"
      :aria-expanded="isShown"
      :aria-label="label"
      :title="t('serverports.hintOfButton')"
      @mousedown.prevent
      @click="isShown = !isShown"
    >
      <WindowIcon name="plug" />
      {{ t('serverports.name') }}
      <span v-if="count" class="count">{{ count }}</span>
    </button>
    <PortsPopover
      v-if="isShown"
      :tab="tab"
      :service="service"
      :ports="ports"
      @close="isShown = false"
    />
  </div>
</template>

<style scoped>
/* Without a position: the popover goes by the whole bar. */
.server-ports {
  flex: none;
}

button {
  gap: 7px;
}

[aria-expanded='true'] {
  background: var(--surface-selected);
}

.count {
  min-width: 18px;
  padding: 0 5px;
  border-radius: 9px;
  background: var(--success);
  color: var(--text-on-color);
  font: 700 12px / 18px var(--font-ui);
}
</style>
