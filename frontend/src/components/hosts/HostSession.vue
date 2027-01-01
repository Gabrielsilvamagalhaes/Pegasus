<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHostSession } from '../../composables/hosts/useHostSession'
import { useNewPaneLayer } from '../../composables/tabs/useNewPaneLayer'
import { useFailureText } from '../../composables/useFailureText'
import { credentialServiceKey } from '../../services/credentials/credentialService'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'

defineProps<{ inert: boolean }>()

const { t } = useI18n()
const inNewPane = useNewPaneLayer()
const textOf = useFailureText()
const { requested, connecting, failure, connected, showSession, retry, cancel } = useHostSession(
  injectRequired(terminalServiceKey),
  injectRequired(credentialServiceKey),
)

const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const statusText = computed(() => {
  if (connecting.value) return t('hosts.connect.connecting')
  return connected.value ? t('hosts.connect.opened') : ''
})
const cancelText = computed(() =>
  t(failure.value ? 'hosts.connect.cancel' : 'hosts.connect.close'),
)
</script>

<template>
  <!-- No button takes the focus here: a key still being typed must not press it. -->
  <div v-if="requested" class="host-layer" :class="{ 'in-pane': inNewPane }" :style="inNewPane ?? {}" :inert="inert">
    <div class="attempt">
      <h1>{{ t('hosts.connect.title', { name: requested.name }) }}</h1>
      <p>{{ t('hosts.list.target', { ...requested }) }}</p>
      <p v-if="statusText" role="status">{{ statusText }}</p>
      <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
      <div class="actions">
        <button v-if="connected" type="button" class="primary" name="show-session" @click="showSession">
          {{ t('hosts.connect.show') }}
        </button>
        <button v-if="failureText" type="button" class="primary" name="retry" @click="retry">
          {{ t('hosts.connect.submit') }}
        </button>
        <button type="button" name="cancel" @click="cancel">{{ cancelText }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.attempt {
  display: grid;
  gap: 14px;
  width: min(480px, 100% - 32px);
  margin: 0 auto;
  padding-top: 12vh;
}

.actions {
  display: flex;
  gap: 10px;
}
</style>
