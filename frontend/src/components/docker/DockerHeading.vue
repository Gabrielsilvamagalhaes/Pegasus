<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import SystemLogo from '../icons/SystemLogo.vue'
import WindowIcon from '../icons/WindowIcon.vue'

/** `detail` is a line under the title: the versions, or what is wrong. */
defineProps<{ title: string; detail: string; reading?: boolean; refreshable?: boolean }>()
const emit = defineEmits<{ refresh: []; close: [] }>()

const { t } = useI18n()
</script>

<template>
  <div class="heading">
    <SystemLogo name="docker" :size="20" />
    <div class="words">
      <h2 :title="title">{{ title }}</h2>
      <span :title="detail">{{ detail }}</span>
    </div>
    <button
      v-if="refreshable"
      type="button"
      class="icon"
      name="refresh-docker"
      :aria-label="t('docker.refresh')"
      :title="t('docker.refresh')"
      :aria-busy="reading"
      @click="emit('refresh')"
    >
      <WindowIcon name="refresh" />
    </button>
    <button
      type="button"
      class="icon"
      name="close-docker"
      :aria-label="t('docker.close')"
      :title="t('docker.close')"
      @click="emit('close')"
    >
      <WindowIcon name="close" />
    </button>
  </div>
</template>

<style scoped>
.heading {
  display: flex;
  flex: none;
  gap: 10px;
  align-items: center;
  min-height: 50px;
  padding: 0 6px 0 14px;
}

.words {
  display: grid;
  flex: 1;
  min-width: 0;
}

h2 {
  font-size: 13px;
}

h2,
span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

span {
  color: var(--text-muted);
  font-size: 12px;
}

button {
  width: 30px;
  min-height: 30px;
}

[aria-busy="true"] svg {
  animation: turn 1s linear infinite;
}

@keyframes turn {
  to {
    transform: rotate(1turn);
  }
}

@media (prefers-reduced-motion: reduce) {
  [aria-busy="true"] svg {
    animation: none;
    opacity: 0.5;
  }
}
</style>
