<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ContainerCondition } from '../../types/docker/docker'

/** The state of a container, by its shape and its color. */
const props = defineProps<{ condition: ContainerCondition; working: boolean }>()
const { t } = useI18n()
const state = computed(() => (props.working ? 'working' : props.condition))
</script>

<template>
  <span class="dot" :class="state" role="img" :aria-label="t(`docker.state.${state}`)" />
</template>

<style scoped src="./containerDot.css"></style>
