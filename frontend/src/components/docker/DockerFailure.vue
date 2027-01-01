<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { CallFailure } from '../../services/callFailure'
import PanelFailure from '../window/PanelFailure.vue'

/** What Docker did not do, which is the title, and why in its own words. */
defineProps<{ title: string; failure: CallFailure }>()
const emit = defineEmits<{ dismiss: [] }>()

const { t } = useI18n()
</script>

<template>
  <PanelFailure
    name="docker"
    :title="title"
    :dismiss-label="t('docker.dismiss')"
    :failure="failure"
    @dismiss="emit('dismiss')"
  />
</template>
