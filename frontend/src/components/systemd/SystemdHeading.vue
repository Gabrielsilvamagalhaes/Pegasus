<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import WindowIcon from '../icons/WindowIcon.vue'
import PanelHeading from '../window/PanelHeading.vue'

/** `detail` is a line under the title: the version of systemd, or that it is being read. */
defineProps<{ title: string; detail: string; reading?: boolean; refreshable?: boolean }>()
const emit = defineEmits<{ refresh: []; close: [] }>()

const { t } = useI18n()
</script>

<template>
  <PanelHeading
    :title="title"
    :detail="detail"
    name="services"
    :refresh-label="t('systemd.refresh')"
    :close-label="t('systemd.close')"
    :reading="reading"
    :refreshable="refreshable"
    @refresh="emit('refresh')"
    @close="emit('close')"
  >
    <WindowIcon class="mark" name="server" :size="20" />
  </PanelHeading>
</template>

<style scoped>
.mark {
  color: var(--success);
}
</style>
