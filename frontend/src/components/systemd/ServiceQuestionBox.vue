<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { serviceName } from '../../composables/systemd/serviceGroups'
import type { ServiceQuestion, TypedSudoPassword } from '../../composables/systemd/useServiceActions'
import type { SystemdUnit } from '../../types/systemd/systemd'
import ServicePassword from './ServicePassword.vue'

/** Asks before a service stops, or for the password of sudo, under the service. */
const props = defineProps<{
  question: ServiceQuestion
  service: SystemdUnit
  user: string
  maySave: boolean
}>()
const emit = defineEmits<{ answer: [typed: TypedSudoPassword]; cancel: [] }>()

const risks = { '': '', ssh: 'Ssh', network: 'Network', system: 'System' } as const

const { t } = useI18n()
const box = useTemplateRef<HTMLFormElement>('box')
const secret = useTemplateRef<InstanceType<typeof ServicePassword>>('secret')
const harmless = useTemplateRef<HTMLButtonElement>('harmless')
const name = computed(() => serviceName(props.service))
const isStop = computed(() => props.question.action === 'stop')
const wantsPassword = computed(() => props.question.about !== 'action')
const text = computed(() => {
  const { action, about } = props.question
  if (about === 'wrong') return t(`systemd.wrongPassword.${action}`, { name: name.value })
  if (about === 'password') return t(`systemd.askRoot.${action}`, { name: name.value })
  const isPlain = action === 'restart' && props.service.risk === 'system'
  return t(`systemd.ask.${action}${isPlain ? '' : risks[props.service.risk]}`, { name: name.value })
})

// On the harmless one: an Enter too many stops nothing.
onMounted(() => {
  if (!wantsPassword.value) harmless.value?.focus()
})

function onSubmit(): void {
  const typed = secret.value?.typed()
  if (typed && !typed.password) secret.value?.focus()
  else emit('answer', typed ?? { password: '', keep: false })
}

function onEscape(): void {
  // As a dialog does, for the guard of the password: the user made it leave.
  box.value?.dispatchEvent(new Event('cancel'))
  emit('cancel')
}
</script>

<template>
  <form
    ref="box"
    class="question"
    role="alertdialog"
    :aria-label="text"
    @submit.prevent="onSubmit"
    @keydown.esc.stop="onEscape"
  >
    <p>
      <strong v-if="question.about === 'wrong'">{{ t('systemd.wrongPassword.title') }}</strong>
      {{ text }}
    </p>
    <ServicePassword
      v-if="wantsPassword"
      ref="secret"
      :user="user"
      :service="name"
      :may-save="maySave"
    />
    <button type="submit" class="small" :class="{ danger: isStop }" name="confirm-service">
      {{ t(`systemd.confirm.${question.action}`) }}
    </button>
    <button
      ref="harmless"
      type="button"
      class="small"
      name="cancel-service"
      @click="emit('cancel')"
    >
      {{ t(isStop ? 'systemd.keepRunning' : 'systemd.cancel') }}
    </button>
  </form>
</template>

<style scoped>
.question {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  padding: 4px 12px 12px 27px;
}

p {
  flex: 1 0 100%;
  min-width: 0;
  overflow-wrap: anywhere;
}

strong {
  color: var(--danger);
  font-weight: 600;
}
</style>
