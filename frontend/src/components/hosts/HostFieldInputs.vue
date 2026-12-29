<script setup lang="ts">
import { onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { HostFields } from '../../composables/hosts/useHostForm'

/** `fields` is the form's reactive object, edited in place. The icon goes before the name. */
const props = defineProps<{ fields: HostFields }>()

const { t } = useI18n()
const firstInput = useTemplateRef<HTMLInputElement>('firstInput')
const inputs = props.fields

onMounted(() => firstInput.value?.focus())
</script>

<template>
  <div class="identity">
    <slot name="icon" />
    <label>
      {{ t('hosts.form.name') }}
      <input ref="firstInput" v-model="inputs.name" name="host-name" spellcheck="false" />
    </label>
  </div>
  <div class="endpoint">
  <label>
    {{ t('hosts.form.address') }}
    <input v-model="inputs.address" name="host-address" class="code" spellcheck="false" />
  </label>
  <label>
    {{ t('hosts.form.port') }}
    <input v-model="inputs.port" name="host-port" class="code" inputmode="numeric" />
  </label>
  </div>
  <label>
    {{ t('hosts.form.user') }}
    <input v-model="inputs.user" name="host-user" class="code" spellcheck="false" />
  </label>
  <label>
    {{ t('hosts.form.tags') }}
    <input v-model="inputs.tags" name="host-tags" spellcheck="false" />
  </label>
</template>

<style scoped>
label {
  display: grid;
  gap: 6px;
  color: var(--text-muted);
}

.identity {
  position: relative;
  display: flex;
  gap: 12px;
}

.identity label {
  flex: 1;
  min-width: 0;
}

.endpoint {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 76px;
  gap: 12px;
}

.code {
  font-family: var(--font-terminal);
}
</style>
