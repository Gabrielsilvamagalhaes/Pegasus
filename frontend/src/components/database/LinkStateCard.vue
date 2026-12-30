<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDatabasePlace } from '../../composables/database/useDatabasePlace'
import { waitingChanges } from '../../stores/database/useDatabaseStore'
import type { DatabaseConnection } from '../../types/database/connection'
import type { DatabaseLink } from '../../types/database/document'
import DatabasePasswordForm from './DatabasePasswordForm.vue'
import FailureCard from './FailureCard.vue'

/** How a connection is doing while it is not open, and what the user can do. */
const props = defineProps<{ link: DatabaseLink; connection: DatabaseConnection }>()
const emit = defineEmits<{
  connect: [password: string | null, remembers: boolean]
  cancel: []
  edit: []
}>()

const { t } = useI18n()
const { serverOf } = useDatabasePlace()
const isTypingPassword = ref(false)

const code = computed(() => props.link.failure?.code ?? '')
const needsPassword = computed(
  () => code.value === 'database.password_needed' || isTypingPassword.value,
)
/** MySQL can refuse the password of the keyring, which another place changed. */
const failure = computed(() => {
  const { failure: known, wasTyped } = props.link
  const isSaved = known?.code === 'database.login_refused' && !wasTyped
  return known && isSaved ? { ...known, code: 'database.loginSaved' } : known
})
const connecting = computed(() =>
  props.connection.reach === 'direct'
    ? t('database.state.connectingDirect')
    : t('database.state.connectingServer', { server: serverOf(props.connection) }),
)
const lostText = computed(() => {
  const count = waitingChanges(props.link)
  return count ? t('database.state.lostChanges', count) : t('database.state.lostText')
})
watch(
  () => props.link.state,
  () => {
    isTypingPassword.value = false
  },
)
</script>

<template>
  <div class="state" :class="{ alone: !link.documents.length }">
    <div v-if="link.state === 'connecting'" class="card" role="status">
      <h2>{{ t('database.state.connecting', { name: connection.name }) }}</h2>
      <p>{{ connecting }}</p>
      <button type="button" name="cancel-connection" @click="emit('cancel')">
        {{ t('database.state.cancel') }}
      </button>
    </div>
    <div v-else-if="link.state === 'lost'" class="card" role="alert">
      <h2 class="failure">{{ t('database.state.lost', { place: serverOf(connection) }) }}</h2>
      <p>{{ lostText }}</p>
      <button type="button" name="connect-again" @click="emit('connect', null, false)">
        {{ t('database.state.reconnect') }}
      </button>
    </div>
    <DatabasePasswordForm
      v-else-if="needsPassword"
      :user="connection.user"
      :name="connection.name"
      :is-missing="code === 'database.password_needed'"
      @submit="(password, remembers) => emit('connect', password, remembers)"
      @edit="emit('edit')"
    />
    <FailureCard v-else-if="failure" class="card" :failure="failure" :connection="connection">
      <button
        v-if="code === 'database.login_refused'"
        type="button"
        name="enter-password"
        @click="isTypingPassword = true"
      >
        {{ t('database.state.enterPassword') }}
      </button>
      <button v-else type="button" name="try-again" @click="emit('connect', null, false)">
        {{ t('database.state.retry') }}
      </button>
      <button type="button" name="edit-connection" @click="emit('edit')">
        {{ t('database.state.edit') }}
      </button>
    </FailureCard>
  </div>
</template>

<style scoped>
.state {
  flex: none;
  border-bottom: 1px solid var(--border);
}

.alone {
  flex: 1 1 0;
  display: grid;
  place-content: center;
  min-height: 0;
  overflow: auto;
  border-bottom: 0;
}

.card {
  display: grid;
  gap: 6px;
  justify-items: start;
  max-width: 480px;
  padding: 16px 14px;
}

.state:not(.alone) .card {
  max-width: none;
}

h2 {
  font-size: 14px;
}

.card > button {
  margin-top: 6px;
}
</style>
