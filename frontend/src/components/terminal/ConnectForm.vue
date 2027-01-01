<script setup lang="ts">
import { computed, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePickedCard } from '../../composables/hostcards/usePickedCard'
import { useServerPicker } from '../../composables/terminal/useServerPicker'
import type { CallFailure } from '../../services/callFailure'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { Host } from '../../types/hosts/host'
import type { PasswordLogin } from '../../types/terminal/terminal'
import HostCardGrid from '../hostcards/HostCardGrid.vue'
import NoHostsCard from '../hostcards/NoHostsCard.vue'
import WindowIcon from '../icons/WindowIcon.vue'
import ServerSearch from './ServerSearch.vue'
import TypedServerLogin from './TypedServerLogin.vue'

defineProps<{ connecting: boolean; failure: CallFailure | null }>()
const emit = defineEmits<{ connect: [login: PasswordLogin] }>()

const { t } = useI18n()
const store = useHostStore()
const typed = ref('')
const { hosts, target, isWithoutHosts, emptyText } = useServerPicker(typed)
const search = useTemplateRef<InstanceType<typeof ServerSearch>>('search')
const grid = useTemplateRef<InstanceType<typeof HostCardGrid>>('grid')
const login = useTemplateRef<InstanceType<typeof TypedServerLogin>>('login')
const connectTo = (host: Host) => store.requestConnect(host, 'card')
const { current, pointAt, onKeydown } = usePickedCard(
  () => hosts.value,
  () => grid.value?.columns() ?? 1,
  connectTo,
  () => login.value?.focus(),
)
const hint = computed(() => {
  if (target.value) return t('terminal.form.toPassword')
  return current.value ? t('terminal.form.toConnect') : ''
})

/** Only for a gesture of the user: this screen can also appear by itself. */
defineExpose({ focus: () => search.value?.focus() })
</script>

<template>
  <div class="connect">
    <div class="content">
      <div class="heading">
        <h1>{{ t('terminal.form.title') }}</h1>
        <button type="button" name="add-first-host" @click="store.openEditor(null)">
          <WindowIcon name="plus" />
          {{ t('hosts.list.add') }}
        </button>
      </div>
      <ServerSearch
        ref="search"
        v-model="typed"
        :hint="hint"
        :current="current?.name ?? ''"
        @keydown="onKeydown"
      />
      <HostCardGrid
        v-if="hosts.length"
        ref="grid"
        :hosts="hosts"
        :current="current"
        @point="pointAt"
        @connect="connectTo"
      />
      <TypedServerLogin
        v-if="target"
        ref="login"
        :target="target"
        :connecting="connecting"
        :failure="failure"
        @connect="emit('connect', $event)"
        @save="store.openEditor(null, target)"
      />
      <NoHostsCard v-if="isWithoutHosts" />
      <p v-else-if="emptyText" class="empty">{{ emptyText }}</p>
    </div>
  </div>
</template>

<style scoped>
.connect {
  height: 100%;
  overflow: auto;
}

.content {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 18px;
  width: min(1040px, 100%);
  margin: 0 auto;
  padding: 40px 32px 32px;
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

/* A card too, where no list is around it. */
.login {
  gap: 14px;
  width: min(440px, 100%);
  padding: 20px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: color-mix(in srgb, var(--surface-raised) 65%, var(--surface));
}

.empty {
  color: var(--text-muted);
}

@media (max-width: 760px), (max-height: 460px) {
  .content {
    gap: 12px;
    padding: 16px 14px 20px;
  }

  h1 {
    font-size: 20px;
  }
}
</style>
