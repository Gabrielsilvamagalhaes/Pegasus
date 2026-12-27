<script setup lang="ts">
import { inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { auditServiceKey } from '../../services/audit/auditService'
import AuditView from '../../views/audit/AuditView.vue'

// Optional: a window built without the service shows no button and still works.
const service = inject(auditServiceKey, null)
const { t } = useI18n()
const isOpen = ref(false)
</script>

<template>
  <template v-if="service">
    <button type="button" name="toggle-audit" :aria-expanded="isOpen" @click="isOpen = !isOpen">
      {{ t(isOpen ? 'audit.close' : 'audit.open') }}
    </button>
    <AuditView v-if="isOpen" :service="service" />
  </template>
</template>

<style scoped>
button {
  margin: 4px 12px;
  padding: 4px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}
</style>
