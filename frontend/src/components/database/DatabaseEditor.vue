<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDatabaseForm } from '../../composables/database/useDatabaseForm'
import { useDatabasePlace } from '../../composables/database/useDatabasePlace'
import { useLeftUntouched } from '../../composables/hosts/useLeftUntouched'
import type { DatabaseService } from '../../services/database/databaseService'
import type { DatabaseConnection } from '../../types/database/connection'
import MysqlLogo from '../icons/MysqlLogo.vue'
import WindowIcon from '../icons/WindowIcon.vue'
import DatabaseLoginFields from './DatabaseLoginFields.vue'
import DatabaseReachFields from './DatabaseReachFields.vue'
import DatabaseRemoval from './DatabaseRemoval.vue'
import FailureCard from './FailureCard.vue'

/** The form of a new connection, or of a saved one. */
const props = defineProps<{ service: DatabaseService; connection: DatabaseConnection | null }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const { serverOf } = useDatabasePlace()
const login = useTemplateRef<InstanceType<typeof DatabaseLoginFields>>('login')
const actions = useTemplateRef<HTMLElement>('actions')
const isTouched = ref(false)

/**
 * Null takes the saved password. Where there is none, an empty field is a password too:
 * MySQL has users without one.
 */
function typedPassword(): string | null {
  const typed = login.value?.password() ?? ''
  return typed || !props.connection?.hasPassword ? typed : null
}

const form = useDatabaseForm({
  service: props.service,
  connection: props.connection,
  password: typedPassword,
  close: () => emit('close'),
})
const { fields, isBusy, failure, tested } = form
useLeftUntouched(
  () => isTouched.value,
  () => emit('close'),
)

const title = computed(() =>
  props.connection
    ? t('database.form.editTitle', { name: props.connection.name })
    : t('database.form.newTitle'),
)
/** As typed, so that a failure names the server that was tried. */
const typed = computed(() => ({
  ...fields,
  id: '',
  engine: 'mysql' as const,
  port: Number(fields.port),
  hasPassword: false,
}))
const testedText = computed(() => {
  if (!tested.value) return ''
  const facts = { ...tested.value, user: fields.user, server: serverOf(typed.value) }
  return t(`database.form.${fields.reach === 'server' ? 'testedServer' : 'testedDirect'}`, facts)
})

/** What came of it stands at the end of a form that can be longer than the window. */
watch([failure, tested], async () => {
  await nextTick()
  actions.value?.scrollIntoView({ block: 'nearest' })
})

function onFormInput(): void {
  isTouched.value = true
  form.forgetTest()
}
</script>

<template>
  <div class="host-layer editor">
    <!-- novalidate: the backend names the received value, the browser would not. -->
    <form novalidate @input="onFormInput" @submit.prevent="form.submit()">
      <div class="heading">
        <MysqlLogo :size="24" />
        <h1>{{ title }}</h1>
        <button
          type="button"
          class="icon"
          name="close-database-form"
          :aria-label="t('database.form.close')"
          :title="t('database.form.close')"
          @click="emit('close')"
        >
          <WindowIcon name="close" :size="17" />
        </button>
      </div>
      <DatabaseReachFields :fields="fields" :service="service" @change="onFormInput" />
      <DatabaseLoginFields ref="login" :fields="fields" :has-password="!!connection?.hasPassword" />
      <p v-if="testedText" class="tested" role="status">{{ testedText }}</p>
      <FailureCard v-if="failure" class="reason" :failure="failure" :connection="typed" />
      <div ref="actions" class="actions">
        <button type="submit" class="primary" name="connect-database" :disabled="!!isBusy">
          {{ t(isBusy === 'saving' ? 'database.form.connecting' : 'database.form.connect') }}
        </button>
        <button type="button" name="test-database" :disabled="!!isBusy" @click="form.test()">
          {{ t(isBusy === 'testing' ? 'database.form.testing' : 'database.form.test') }}
        </button>
        <DatabaseRemoval
          v-if="connection"
          :connection="connection"
          :service="service"
          :disabled="!!isBusy"
          @confirm="form.remove()"
        />
      </div>
    </form>
  </div>
</template>

<style scoped>
.editor {
  z-index: 30;
}

form {
  display: grid;
  gap: 18px;
  width: min(640px, 100%);
  margin: 0 auto;
  padding: 32px 14px;
}

.heading {
  display: flex;
  gap: 12px;
  align-items: center;
}

h1 {
  flex: 1;
}

.tested {
  color: var(--success);
  font-weight: 600;
}

.reason {
  padding: 0;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

@media (max-width: 560px) {
  form {
    padding: 20px 14px;
  }
}
</style>
