<script setup lang="ts">
import { inject } from 'vue'
import { approvalServiceKey } from '../../services/approval/approvalService'
import ApprovalOverview from './ApprovalOverview.vue'

// Optional: a window built without the service shows no button and still works.
const service = inject(approvalServiceKey, null)
</script>

<template>
  <ApprovalOverview v-if="service" :service="service" />
</template>
