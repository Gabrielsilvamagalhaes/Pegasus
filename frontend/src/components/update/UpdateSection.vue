<script setup lang="ts">
import { inject } from 'vue'
import { updateServiceKey } from '../../services/update/updateService'
import UpdateControl from './UpdateControl.vue'

// Optional: a window built without the service shows no row and still works.
const service = inject(updateServiceKey, null)
</script>

<template>
  <UpdateControl v-if="service" :service="service" />
</template>
