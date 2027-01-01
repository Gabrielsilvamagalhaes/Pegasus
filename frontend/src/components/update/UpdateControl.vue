<script setup lang="ts">
import { storeToRefs } from 'pinia'
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { releaseAddress } from '../../composables/update/releasePages'
import { downloadedPercent } from '../../composables/update/updateProgress'
import { useUpdateToast } from '../../composables/update/useUpdateToast'
import { useFailureText } from '../../composables/useFailureText'
import type { UpdateService } from '../../services/update/updateService'
import { linkOpenerKey } from '../../services/window/linkOpener'
import { useSettingsStore } from '../../stores/settings/useSettingsStore'
import { useUpdateStore } from '../../stores/update/useUpdateStore'
import UpdateDialog from './UpdateDialog.vue'
import UpdateToast from './UpdateToast.vue'

const props = defineProps<{ service: UpdateService }>()

const { t } = useI18n()
const textOf = useFailureText()
const settings = useSettingsStore()
const links = inject(linkOpenerKey, null)
const updates = useUpdateStore()
const update = updates.updateOf(props.service)
const { state } = update
const { isReading } = storeToRefs(updates)
const { kind: toastKind, isOfferPutOff, putOff } = useUpdateToast(update, isReading)
const failure = computed(() => update.failure.value ?? state.value?.failure ?? null)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))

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

function openDialog(): void {
  isReading.value = true
  void update.refresh()
}

/** What an update brought is told once. A version without a text has a page on GitHub. */
function onToastNews(): void {
  if (toastKind.value === 'updated') putOff()
  if (state.value?.news.length) openDialog()
  else void links?.open(releaseAddress(state.value?.available ?? ''))
}

/** With nothing new it leads to the settings. A toast that was put off comes back. */
function onRowClick(): void {
  if (!state.value?.available) settings.open('preferences')
  else if (isOfferPutOff.value) isOfferPutOff.value = false
  else openDialog()
}

function onInstall(): void {
  isOfferPutOff.value = false
  void update.install()
}
</script>

<template>
  <!-- Only a press of the user opens the dialog, and nothing here takes the focus. -->
  <div v-if="state" class="update">
    <button v-if="state.updatable" type="button" name="open-update" class="quiet small" @click="onRowClick">
      <span :class="{ news: state.available }">{{ rowText }}</span>
    </button>
    <p v-else>{{ developmentText }}</p>
    <!-- Not in the sidebar, which a narrow window hides: a hidden dialog would still
         keep the rest of the window from being used. -->
    <Teleport to="body">
      <UpdateToast
        :kind="toastKind"
        :state="state"
        :failure="failureText"
        @install="onInstall"
        @cancel="update.cancelDownload()"
        @restart="update.restart()"
        @details="openDialog"
        @news="onToastNews"
        @later="putOff"
      />
      <UpdateDialog
        v-if="isReading"
        :state="state"
        :failure="failure"
        @install="onInstall"
        @cancel="update.cancelDownload()"
        @restart="update.restart()"
        @close="isReading = false"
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
