<script setup lang="ts">
import { inject } from 'vue'
import { panicServiceKey } from '../../services/panic/panicService'
import AboveModal from '../window/AboveModal.vue'
import { panicRight, panicWidth } from '../window/headerPlaces'
import PanicBar from './PanicBar.vue'

// Optional: a window built without the service shows no button and still works.
const service = inject(panicServiceKey, null)
</script>

<template>
  <!-- The agent can be stopped whatever the window asks (issue #17). -->
  <AboveModal v-if="service" :width="panicWidth" :right="panicRight">
    <PanicBar :service="service" />
  </AboveModal>
</template>
