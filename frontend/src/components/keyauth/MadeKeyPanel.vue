<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { HostFormSubject } from '../../composables/hosts/useHostForm'
import { keyAlgorithmName } from '../../composables/keyauth/keyAlgorithm'
import { injectRequired } from '../../services/injectRequired'
import type { SshKeyService } from '../../services/keyauth/sshKeyService'
import { terminalClipboardKey } from '../../services/terminal/terminalClipboard'
import type { MadeKey } from '../../types/keyauth/sshKey'
import WindowIcon from '../icons/WindowIcon.vue'
import KeyInstallCard from './KeyInstallCard.vue'

/** A key that was just made: its public half, and the way to the server. */
const props = defineProps<{
  made: MadeKey
  hasPassphrase: boolean
  service: SshKeyService
  subject: HostFormSubject
}>()
const emit = defineEmits<{ use: [] }>()

const { t } = useI18n()
const clipboard = injectRequired(terminalClipboardKey)
const copied = ref(false)
/** Leaving would stop the key on its way to the server. */
const isInstalling = ref(false)
const facts = computed(() => {
  const algorithm = t(`keyauth.file.algorithm.${keyAlgorithmName(props.made.algorithm)}`)
  return t(`keyauth.made.${props.hasPassphrase ? 'locked' : 'open'}`, { algorithm })
})

async function onCopyPublicKeyClick(): Promise<void> {
  await clipboard.write(props.made.line)
  copied.value = true
}
</script>

<template>
  <div class="facts">
    <strong class="mono">{{ made.path }}</strong>
    <span>{{ facts }}</span>
    <span class="mono fingerprint">{{ made.fingerprint }}</span>
  </div>
  <div class="public">
    <div class="heading">
      <span>{{ t('keyauth.made.publicKey') }}</span>
      <button type="button" class="small quiet" name="copy-public-key" @click="onCopyPublicKeyClick">
        <WindowIcon :name="copied ? 'done' : 'copy'" />
        <span aria-live="polite">{{ t(copied ? 'keyauth.made.copied' : 'keyauth.made.copy') }}</span>
      </button>
    </div>
    <div class="line mono" data-public-key>{{ made.line }}</div>
  </div>
  <KeyInstallCard :path="made.path" :service="service" :subject="subject" @busy="isInstalling = $event" />
  <div class="actions">
    <button type="button" class="primary" :disabled="isInstalling" name="use-new-key" @click="emit('use')">
      {{ t('keyauth.made.use') }}
    </button>
  </div>
</template>

<style scoped>
.facts,
.public {
  display: grid;
  gap: 2px;
  color: var(--text-muted);
}

.facts strong {
  color: var(--text);
}

.mono {
  font-family: var(--font-terminal);
  overflow-wrap: anywhere;
  user-select: text;
}

.fingerprint,
.line {
  font-size: 12px;
}

.public {
  gap: 6px;
}

.heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.line {
  max-height: 140px;
  padding: 10px 12px;
  overflow-y: auto;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text);
  user-select: all;
}

.actions {
  display: flex;
  justify-content: flex-end;
}
</style>
