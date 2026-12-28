<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const terms = ['control', 'reads', 'shell', 'sudo', 'stop'] as const

const { t } = useI18n()
</script>

<template>
  <!-- What sharing means, the same wherever the user is about to agree to it. -->
  <ul class="terms">
    <li v-for="term in terms" :key="term">{{ t(`share.terms.${term}`) }}</li>
  </ul>
</template>

<style scoped>
.terms {
  display: grid;
  gap: 6px;
  margin: 0;
  padding-left: 18px;
  color: var(--text);
}
</style>
