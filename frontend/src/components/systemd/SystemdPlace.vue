<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useServerPlace } from '../../composables/tabs/useServerPlace'
import DockerNote from '../docker/DockerNote.vue'
import SystemdHeading from './SystemdHeading.vue'

/** Why there is no server to show, and the way on. */
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const { place, host } = useServerPlace()
</script>

<template>
  <SystemdHeading :title="t('systemd.title')" detail="" @close="emit('close')" />
  <DockerNote :title="t(`systemd.place.${place}.title`, { host })">
    {{ t(`systemd.place.${place}.text`) }}
  </DockerNote>
</template>
