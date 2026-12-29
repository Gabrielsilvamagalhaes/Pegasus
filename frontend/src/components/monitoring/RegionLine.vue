<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRegionText } from '../../composables/monitoring/useRegionText'
import { linkOpenerKey } from '../../services/window/linkOpener'
import type { ServerRegion } from '../../types/monitoring/monitoring'
import WindowIcon from '../icons/WindowIcon.vue'

/** Where a server is hosted. */
const props = defineProps<{ region: ServerRegion }>()

/** The license of the data asks for this link wherever an estimate shows. */
const sourceAddress = 'https://db-ip.com'

const { t } = useI18n()
const links = inject(linkOpenerKey, null)
const regionText = useRegionText()
const text = computed(() => regionText(props.region))

function onSourceClick(): void {
  void links?.open(sourceAddress)
}
</script>

<template>
  <p class="region">
    <WindowIcon name="pin" :size="15" />
    <span>
      <span class="place">{{ text.place }}</span>
      <template v-if="text.told">{{ ` ${text.told}` }}</template>
      <i18n-t v-if="region.isEstimate" keypath="monitoring.region.estimated" tag="span">
        <template #source>
          <a :href="sourceAddress" @click.prevent="onSourceClick">{{
            t('monitoring.region.source')
          }}</a>
        </template>
      </i18n-t>
    </span>
  </p>
</template>

<style scoped>
.region {
  display: flex;
  gap: 6px;
  margin-top: 2px;
  color: var(--text-muted);
}

svg {
  margin-top: 2px;
}

.place {
  color: var(--text);
}

a {
  color: var(--you);
}
</style>
