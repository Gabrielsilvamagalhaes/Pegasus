<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useServerPlace } from '../../composables/tabs/useServerPlace'
import DockerHeading from './DockerHeading.vue'
import DockerNote from './DockerNote.vue'

/** Why there is no server to show, and the way on. */
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const { place, host } = useServerPlace()
</script>

<template>
  <DockerHeading :title="t('docker.title')" detail="" @close="emit('close')" />
  <DockerNote :title="t(`docker.place.${place}.title`, { host })">
    {{ t(`docker.place.${place}.text`) }}
  </DockerNote>
</template>
