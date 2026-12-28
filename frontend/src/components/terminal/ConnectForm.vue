<script setup lang="ts">
import { computed, inject, ref, shallowRef, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAllowedHosts } from '../../composables/agentaccess/useAllowedHosts'
import { useServerPicker } from '../../composables/terminal/useServerPicker'
import { agentAccessServiceKey } from '../../services/agentaccess/agentAccessService'
import type { CallFailure } from '../../services/callFailure'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { HostId } from '../../types/hosts/host'
import type { PasswordLogin } from '../../types/terminal/terminal'
import WindowIcon from '../icons/WindowIcon.vue'
import OptionPicker from '../picker/OptionPicker.vue'
import TypedServerLogin from './TypedServerLogin.vue'

defineProps<{ connecting: boolean; failure: CallFailure | null }>()
const emit = defineEmits<{ connect: [login: PasswordLogin] }>()

const { t } = useI18n()
const hosts = useHostStore()
// Optional, as in HostList.vue: without it no host is marked.
const access = inject(agentAccessServiceKey, null)
const allowed = access ? useAllowedHosts(access) : shallowRef<ReadonlySet<HostId>>(new Set())
const typed = ref('')
const { options, target, emptyText, pick } = useServerPicker(typed, allowed)
const picker = useTemplateRef<InstanceType<typeof OptionPicker>>('picker')
const login = useTemplateRef<InstanceType<typeof TypedServerLogin>>('login')
const hint = computed(() => t(target.value ? 'terminal.form.toPassword' : 'terminal.form.toConnect'))

/** Only for a gesture of the user: this screen can also appear by itself. */
defineExpose({ focus: () => picker.value?.focus() })
</script>

<template>
  <div class="connect">
    <div class="heading">
      <h1>{{ t('terminal.form.title') }}</h1>
      <button type="button" name="add-first-host" @click="hosts.openEditor(null)">
        <WindowIcon name="plus" />
        {{ t('hosts.list.add') }}
      </button>
    </div>
    <OptionPicker
      ref="picker"
      v-model="typed"
      name="server"
      :label="t('terminal.form.search')"
      :options="options"
      :empty="emptyText"
      :hint="hint"
      @pick="pick"
      @submit="login?.focus()"
    >
      <TypedServerLogin
        v-if="target"
        ref="login"
        :target="target"
        :connecting="connecting"
        :failure="failure"
        @connect="emit('connect', $event)"
        @save="hosts.openEditor(null, target)"
      />
    </OptionPicker>
  </div>
</template>

<style scoped>
.connect {
  display: flex;
  flex-direction: column;
  gap: 20px;
  width: min(640px, 100% - 28px);
  max-height: 100%;
  margin: 0 auto;
  padding: 48px 0 16px;
}

.heading {
  display: flex;
  gap: 16px;
  align-items: center;
  justify-content: space-between;
}

h1 {
  font-size: 26px;
}

@media (max-width: 760px), (max-height: 460px) {
  .connect {
    gap: 12px;
    padding-top: 16px;
  }

  h1 {
    font-size: 20px;
  }
}
</style>
