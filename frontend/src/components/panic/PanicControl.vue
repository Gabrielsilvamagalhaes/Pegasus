<script setup lang="ts">
import { inject } from 'vue'
import { panicServiceKey } from '../../services/panic/panicService'
import PanicBar from './PanicBar.vue'

// Optional: a window built without the service shows no button and still works.
const service = inject(panicServiceKey, null)
</script>

<template>
  <PanicBar v-if="service" :service="service" />
</template>
