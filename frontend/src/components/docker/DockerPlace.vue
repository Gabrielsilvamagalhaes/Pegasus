<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useComingBack } from '../../composables/reconnect/useComingBack'
import { useTabStore } from '../../stores/tabs/useTabStore'
import DockerHeading from './DockerHeading.vue'
import DockerNote from './DockerNote.vue'

/** Why there is no server to show, and the way on. */
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const tabs = useTabStore()
const comesBack = useComingBack(() => tabs.activeTab)
const place = computed(() => {
  if (!tabs.activeTab) return 'none'
  if (tabs.activeTab.waiting) return 'waiting'
  return comesBack.value ? 'connecting' : 'ended'
})
const host = computed(() => tabs.activeTab?.label || tabs.activeTab?.address || '')
</script>

<template>
  <DockerHeading :title="t('docker.title')" detail="" @close="emit('close')" />
  <DockerNote :title="t(`docker.place.${place}.title`, { host })">
    {{ t(`docker.place.${place}.text`) }}
  </DockerNote>
</template>
