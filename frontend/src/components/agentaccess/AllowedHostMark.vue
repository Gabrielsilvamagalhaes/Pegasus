<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import WindowIcon from '../icons/WindowIcon.vue'

const { t } = useI18n()
</script>

<template>
  <span class="allowed" :title="t('agentaccess.allowed')">
    <WindowIcon name="check" :size="15" :label="t('agentaccess.allowed')" />
  </span>
</template>

<style scoped>
.allowed {
  display: flex;
  flex: none;
  color: var(--text-muted);
}
</style>
