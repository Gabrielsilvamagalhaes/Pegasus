<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import SystemLogo from '../icons/SystemLogo.vue'
import PanelHeading from '../window/PanelHeading.vue'

/** `detail` is a line under the title: the versions, or what is wrong. */
defineProps<{ title: string; detail: string; reading?: boolean; refreshable?: boolean }>()
const emit = defineEmits<{ refresh: []; close: [] }>()

const { t } = useI18n()
</script>

<template>
  <PanelHeading
    :title="title"
    :detail="detail"
    name="docker"
    :refresh-label="t('docker.refresh')"
    :close-label="t('docker.close')"
    :reading="reading"
    :refreshable="refreshable"
    @refresh="emit('refresh')"
    @close="emit('close')"
  >
    <SystemLogo name="docker" :size="20" />
  </PanelHeading>
</template>
