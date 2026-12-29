<script setup lang="ts">
import { useSettingsLeaving } from '../../composables/settings/useSettingsLeaving'
import { useSettingsStore } from '../../stores/settings/useSettingsStore'
import SettingsWindow from './SettingsWindow.vue'

const settings = useSettingsStore()
useSettingsLeaving()
</script>

<template>
  <SettingsWindow v-if="settings.isOpen" />
</template>
