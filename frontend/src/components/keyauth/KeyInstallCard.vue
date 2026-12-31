<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { HostFormSubject } from '../../composables/hosts/useHostForm'
import { useKeyInstall } from '../../composables/keyauth/useKeyInstall'
import { useFailureText } from '../../composables/useFailureText'
import type { SshKeyService } from '../../services/keyauth/sshKeyService'
import WindowIcon from '../icons/WindowIcon.vue'
import KeyInstallPassword from './KeyInstallPassword.vue'

/** Puts a new key on the host of the form, which asks for a password only if it must. */
const props = defineProps<{ path: string; service: SshKeyService; subject: HostFormSubject }>()

const emit = defineEmits<{ busy: [isBusy: boolean] }>()

const { t } = useI18n()
const textOf = useFailureText()
const { state, failure, start } = useKeyInstall(props.service, props.path, props.subject.candidate)
const isTyped = ref(false)

const host = computed(() => props.subject.name() || t('keyauth.install.thisHost'))
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const mayStart = computed(() => ['idle', 'failed', 'refused'].includes(state.value))
const heading = computed(() => t(`keyauth.install.${headings[state.value]}`, { host: host.value }))
const headings = {
  idle: 'title',
  asking: 'title',
  busy: 'busy',
  done: 'done',
  failed: 'failed',
  refused: 'refused',
} as const

/** Empty while the form of the host cannot be read, which trying says too. */
const user = computed(() => {
  try {
    return props.subject.candidate().user
  } catch {
    return ''
  }
})

watch(state, (now) => emit('busy', now === 'busy'))

async function onPasswordSubmit(password: string): Promise<void> {
  isTyped.value = true
  await start(password)
}

async function onInstallClick(): Promise<void> {
  isTyped.value = false
  await start()
}
</script>

<template>
  <div class="card" :data-install="state">
    <div class="what" role="status">
      <h3>
        <WindowIcon v-if="state === 'done'" name="done" class="done" />
        {{ heading }}
      </h3>
      <i18n-t v-if="state === 'idle' || state === 'asking'" keypath="keyauth.install.note" tag="p">
        <template #file><code>~/.ssh/authorized_keys</code></template>
        <template #user>{{ user }}</template>
      </i18n-t>
      <p v-if="state === 'busy'">
        {{ t(isTyped ? 'keyauth.install.busyTyped' : 'keyauth.install.busyNote') }}
      </p>
      <p v-if="state === 'done'">{{ t('keyauth.install.doneNote') }}</p>
    </div>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <p v-if="state === 'failed'">{{ t('keyauth.install.byHand') }}</p>
    <KeyInstallPassword
      v-if="state === 'asking'"
      :user="user"
      :host="host"
      @submit="onPasswordSubmit"
    />
    <button v-if="mayStart" type="button" class="start" name="put-key-on-host" @click="onInstallClick">
      <WindowIcon name="upload" />
      {{ t('keyauth.install.start', { host }) }}
    </button>
  </div>
</template>

<style scoped>
.card,
.what {
  display: grid;
  gap: 10px;
  min-width: 0;
  overflow-wrap: anywhere;
}

.card {
  padding: 12px;
  border: 1px solid var(--border);
  border-radius: 10px;
}

.what {
  gap: 2px;
}

h3 {
  display: flex;
  gap: 8px;
  align-items: center;
  margin: 0;
  font: 600 13px / 1.45 var(--font-ui);
}

p:not(.failure) {
  color: var(--text-muted);
}

code {
  font-family: var(--font-terminal);
  font-size: 12px;
}

.done {
  color: var(--success);
}

.start {
  justify-self: start;
  max-width: 100%;
}
</style>
