<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAlertText } from '../../composables/serveralert/useAlertText'
import { useRaisedAlert } from '../../composables/serveralert/useRaisedAlert'
import type { ServerAlertService } from '../../services/serveralert/serverAlertService'
import { useViewTabStore } from '../../stores/tabs/useViewTabStore'
import GlassPlate from '../glass/GlassPlate.vue'
import WindowIcon from '../icons/WindowIcon.vue'

/** Tells of a new alert in a corner of the window. It never takes the focus. */
const props = defineProps<{ service: ServerAlertService }>()

const { t } = useI18n()
const { short, more } = useAlertText()
const views = useViewTabStore()
const { raised, dismiss } = useRaisedAlert(props.service)
const title = computed(() => {
  const alert = raised.value
  return alert ? t('serveralert.toast.title', { name: alert.name, what: short(alert) }) : ''
})

function onShowClick(): void {
  const alert = raised.value
  if (alert) views.open({ kind: 'monitoring', server: { ...alert.server, name: alert.name } })
}
</script>

<template>
  <Teleport to="body">
    <!-- A screen reader hears of what changes in here, and it is there before that. -->
    <p class="said" role="status">{{ title }}</p>
    <section v-if="raised" class="corner-toast alert-toast" data-glass="over" :aria-label="title">
      <GlassPlate />
      <WindowIcon class="sign" name="warning" :size="20" />
      <div class="content">
        <div class="text">
          <strong aria-hidden="true">{{ title }}</strong>
          <p>{{ more(raised) }}</p>
        </div>
        <div class="actions">
          <button type="button" class="small" name="show-alert" @click="onShowClick">
            {{ t('serveralert.toast.show') }}
          </button>
          <button type="button" class="quiet small" name="dismiss-alert" @click="dismiss">
            {{ t('serveralert.toast.dismiss') }}
          </button>
        </div>
      </div>
    </section>
  </Teleport>
</template>

<style scoped src="../window/cornerToast.css"></style>
<style scoped>
.sign {
  color: var(--danger);
}
</style>
