<script setup lang="ts">
import { useI18n } from 'vue-i18n'

/** Says that Docker runs as another user, and goes back to the one that is logged in. */
defineProps<{ user: string }>()
const emit = defineEmits<{ stop: [] }>()
const { t } = useI18n()
</script>

<template>
  <div class="user">
    <i18n-t keypath="docker.user.line" tag="span">
      <template #user>
        <strong>{{ user }}</strong>
      </template>
    </i18n-t>
    <button type="button" name="stop-docker-user" @click="emit('stop')">
      {{ t('docker.user.stop', { user }) }}
    </button>
  </div>
</template>

<style scoped>
.user {
  display: flex;
  flex: none;
  gap: 10px;
  align-items: center;
  margin: 0 10px 10px;
  padding: 6px 6px 6px 12px;
  border-radius: 8px;
  background: var(--surface-raised);
}

span {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}

button {
  flex: none;
  min-height: 28px;
  padding: 0 10px;
  font-size: 12px;
}
</style>
