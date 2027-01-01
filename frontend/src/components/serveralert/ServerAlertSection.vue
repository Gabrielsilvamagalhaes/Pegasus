<script setup lang="ts">
import { inject } from 'vue'
import { serverAlertServiceKey } from '../../services/serveralert/serverAlertService'
import ServerAlertToast from './ServerAlertToast.vue'

/** The alerts of servers over the whole window, or nothing in one without the service. */
const service = inject(serverAlertServiceKey, null)
</script>

<template>
  <ServerAlertToast v-if="service" :service="service" />
</template>
