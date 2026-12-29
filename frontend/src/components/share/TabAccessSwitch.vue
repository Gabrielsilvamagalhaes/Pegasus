<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTabAccess } from '../../composables/share/useTabAccess'
import { useFailureText } from '../../composables/useFailureText'
import { injectRequired } from '../../services/injectRequired'
import { shareServiceKey } from '../../services/share/shareService'
import type { SessionTab } from '../../types/tabs/tab'

const props = defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
const textOf = useFailureText()
const { access, failure, setPrivate } = useTabAccess(
  injectRequired(shareServiceKey),
  () => props.tab,
)
const isOpen = computed(() => access.value === 'open')
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
</script>

<template>
  <span v-if="failureText" class="failure" role="alert">{{ failureText }}</span>
  <!-- A click leaves the focus in the terminal: the user goes on typing there. -->
  <button
    v-if="access !== 'out_of_reach'"
    type="button"
    role="switch"
    class="quiet small access"
    name="tab-access"
    :aria-checked="isOpen"
    :title="t(isOpen ? 'share.openHint' : 'share.privateHint')"
    @mousedown.prevent
    @click="setPrivate(isOpen)"
  >
    <span class="track" aria-hidden="true"><span class="knob" /></span>
    {{ t('share.access') }}
  </button>
</template>

<style scoped>
.access {
  display: flex;
  flex: none;
  gap: 8px;
  align-items: center;
  color: var(--text);
  white-space: nowrap;
}

.track {
  position: relative;
  width: 30px;
  height: 18px;
  border: 1px solid var(--field-border);
  border-radius: 9px;
  background: var(--surface);
}

.knob {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: var(--text-muted);
}

[aria-checked='true'] .track {
  border-color: var(--agent);
  background: var(--agent);
}

[aria-checked='true'] .knob {
  right: 2px;
  left: auto;
  background: var(--text-on-color);
}
</style>
