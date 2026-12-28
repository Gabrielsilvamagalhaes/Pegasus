<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { downloadedPercent } from '../../composables/update/updateProgress'
import { useUpdate } from '../../composables/update/useUpdate'
import type { UpdateService } from '../../services/update/updateService'
import UpdateDialog from './UpdateDialog.vue'

const props = defineProps<{ service: UpdateService }>()

const { t } = useI18n()
const update = useUpdate(props.service)
const { state, failure } = update
const isOpen = ref(false)

const developmentText = computed(() => {
  const version = state.value?.current
  return version ? t('update.row.developmentVersion', { version }) : t('update.row.development')
})

const rowText = computed(() => {
  if (!state.value) return ''
  const { phase, current, available } = state.value
  if (phase === 'installed') return t('update.row.installed')
  if (phase === 'installing') return t('update.row.installing', { version: available })
  if (phase === 'downloading') {
    const percent = downloadedPercent(state.value)
    return t('update.row.downloading', { version: available, percent })
  }
  if (available) return t('update.row.available', { version: available })
  return t('update.row.current', { version: current })
})

function onRowClick(): void {
  isOpen.value = true
  void update.refresh()
}
</script>

<template>
  <!-- It only ever changes its text. Nothing here opens or takes the focus unless the
       user presses it. -->
  <div v-if="state" class="update">
    <button v-if="state.updatable" type="button" name="open-update" class="quiet small" @click="onRowClick">
      <span :class="{ news: state.available }">{{ rowText }}</span>
    </button>
    <p v-else>{{ developmentText }}</p>
    <!-- Not in the sidebar, which a narrow window hides: a hidden dialog would still
         keep the rest of the window from being used. -->
    <Teleport to="body">
      <UpdateDialog
        v-if="isOpen"
        :state="state"
        :failure="failure ?? state.failure"
        @check="update.check()"
        @install="update.install()"
        @cancel="update.cancelDownload()"
        @restart="update.restart()"
        @automatic="update.setAutomatic"
        @close="isOpen = false"
      />
    </Teleport>
  </div>
</template>

<style scoped>
.update {
  padding: 6px 10px;
}

.update button {
  color: var(--text-muted);
}

.news {
  color: var(--you);
}

p {
  margin: 0;
  padding: 5px 10px;
  color: var(--text-muted);
  font-size: 12px;
}
</style>
