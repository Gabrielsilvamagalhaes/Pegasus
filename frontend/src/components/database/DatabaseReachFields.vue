<script setup lang="ts">
import { onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { DatabaseFields } from '../../composables/database/useDatabaseForm'
import type { DatabaseService } from '../../services/database/databaseService'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { DatabaseReach } from '../../types/database/connection'
import CertificateField from './CertificateField.vue'

/** What a connection is called and how to reach it. `fields` is edited in place. */
const props = defineProps<{ fields: DatabaseFields; service: DatabaseService }>()
const emit = defineEmits<{ change: [] }>()

const { t } = useI18n()
const hosts = useHostStore()
const inputs = props.fields
const first = useTemplateRef<HTMLInputElement>('first')
const reaches: readonly DatabaseReach[] = ['server', 'direct']
const encryptions = ['verified', 'own_certificate', 'none'] as const
/** Where MySQL is for the server it runs on, which means nothing from this computer. */
const loopback = '127.0.0.1'

function onReachClick(reach: DatabaseReach): void {
  if (inputs.reach === reach) return
  inputs.reach = reach
  if (reach === 'direct' && inputs.address === loopback) inputs.address = ''
  if (reach === 'server' && !inputs.address) inputs.address = loopback
  emit('change')
}
onMounted(() => first.value?.focus())
</script>

<template>
  <label>
    <span>{{ t('database.form.name') }}</span>
    <input
      ref="first"
      v-model="inputs.name"
      name="database-name"
      spellcheck="false"
      :placeholder="t('database.form.namePlaceholder')"
    />
  </label>
  <fieldset>
    <legend>{{ t('database.form.reach') }}</legend>
    <div class="choices" data-glass-thumb>
      <button
        v-for="reach in reaches"
        :key="reach"
        type="button"
        class="quiet"
        :name="`reach-${reach}`"
        :aria-pressed="inputs.reach === reach"
        @click="onReachClick(reach)"
      >
        {{ t(`database.form.${reach}`) }}
      </button>
    </div>
  </fieldset>
  <label v-if="inputs.reach === 'server'">
    <span>{{ t('database.form.host') }}</span>
    <select v-model="inputs.hostId" name="database-host">
      <option value="" disabled>{{ t('database.form.chooseHost') }}</option>
      <option v-for="host in hosts.hosts" :key="host.id" :value="host.id">{{ host.name }}</option>
    </select>
    <small>{{ t(hosts.hosts.length ? 'database.form.hostHint' : 'database.form.noHosts') }}</small>
  </label>
  <div class="endpoint">
    <label>
      <span>{{ t(inputs.reach === 'server' ? 'database.form.serverAddress' : 'database.form.address') }}</span>
      <input v-model="inputs.address" name="database-address" class="code" spellcheck="false" />
    </label>
    <label>
      <span>{{ t('database.form.port') }}</span>
      <input v-model="inputs.port" name="database-port" class="code" inputmode="numeric" />
    </label>
  </div>
  <template v-if="inputs.reach === 'direct'">
    <label>
      <span>{{ t('database.form.encryption') }}</span>
      <select v-model="inputs.encryption" name="database-encryption">
        <option v-for="kind in encryptions" :key="kind" :value="kind">
          {{ t(`database.form.encryptions.${kind}`) }}
        </option>
      </select>
      <small>{{ t('database.form.encryptionHint') }}</small>
    </label>
    <CertificateField
      v-if="inputs.encryption === 'own_certificate'"
      v-model="inputs.certificate"
      :service="service"
      @chosen="emit('change')"
    />
  </template>
</template>

<style scoped>
label {
  display: grid;
  gap: 6px;
  align-content: start;
  min-width: 0;
}

label > span,
legend {
  font-weight: 600;
}

legend {
  margin-bottom: 6px;
  padding: 0;
}

select {
  width: 100%;
}

small {
  color: var(--text-muted);
  font-size: inherit;
}

.choices {
  display: flex;
  gap: 2px;
  padding: 2px;
  border-radius: 9px;
  background: var(--surface-raised);
}

.choices button {
  flex: 1;
  min-height: 32px;
  border-radius: 7px;
}

.choices button[aria-pressed="true"] {
  background: var(--surface-selected);
}

.endpoint {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 120px;
  gap: 16px;
}

.code {
  font-family: var(--font-terminal);
}

@media (max-width: 560px) {
  .endpoint {
    grid-template-columns: minmax(0, 1fr) 90px;
  }
}
</style>
