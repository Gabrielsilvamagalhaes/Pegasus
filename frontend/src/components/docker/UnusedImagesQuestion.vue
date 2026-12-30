<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import ConfirmLine from './ConfirmLine.vue'

/** Asks before all the images that no container uses go. */
defineProps<{ count: number }>()
const emit = defineEmits<{ confirm: []; cancel: [] }>()

const { t } = useI18n()
</script>

<template>
  <div class="box">
    <ConfirmLine
      class="ask"
      :question="t('docker.images.ask.unused', { count }, count)"
      :yes="t('docker.images.confirm.image', { count }, count)"
      :no="t('docker.images.keep', count)"
      @confirm="emit('confirm')"
      @cancel="emit('cancel')"
    />
  </div>
</template>

<style scoped src="./dockerList.css"></style>
<style scoped>
.box {
  padding-top: 6px;
}

.ask {
  --confirm-start: 12px;
}
</style>
