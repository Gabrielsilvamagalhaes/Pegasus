<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { auditServiceKey } from '../../services/audit/auditService'
import { usePanelStore } from '../../stores/window/usePanelStore'
import AuditView from '../../views/audit/AuditView.vue'
import WindowIcon from '../icons/WindowIcon.vue'

// Optional: a window built without the service shows no button and still works.
const service = inject(auditServiceKey, null)
const { t } = useI18n()
const panels = usePanelStore()
const isOpen = computed(() => panels.headerPanel === 'audit')
const label = computed(() => t(isOpen.value ? 'audit.close' : 'audit.open'))
</script>

<template>
  <template v-if="service">
    <button
      type="button"
      class="icon"
      name="toggle-audit"
      :aria-expanded="isOpen"
      :aria-label="label"
      :title="label"
      @click="panels.toggleHeaderPanel('audit')"
    >
      <WindowIcon name="log" :size="17" />
    </button>
    <AuditView v-if="isOpen" :service="service" />
  </template>
</template>
