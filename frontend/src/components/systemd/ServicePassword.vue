<script setup lang="ts">
import { onMounted, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFormSecret } from '../../composables/secretentry/useFormSecret'
import type { TypedSudoPassword } from '../../composables/systemd/useServiceActions'

/** The password of sudo, in the question under a service. */
const props = defineProps<{ user: string; service: string; maySave: boolean }>()

const { t } = useI18n()
const section = useTemplateRef<HTMLElement>('section')
// Read from the element, so the password never becomes reactive state.
const field = useTemplateRef<HTMLInputElement>('field')
const keep = ref(false)
useFormSecret(section, () => ({ id: 'service-sudo-password', name: props.service }))

const focus = () => field.value?.focus()
const typed = (): TypedSudoPassword => ({ password: field.value?.value ?? '', keep: keep.value })
onMounted(focus)
defineExpose({ focus, typed })
</script>

<template>
  <div ref="section" class="secret">
    <label class="password">
      {{ t('systemd.password', { user }) }}
      <input
        ref="field"
        type="password"
        name="sudo-password"
        autocomplete="off"
        maxlength="250"
      />
    </label>
    <label v-if="maySave" class="keep">
      <input v-model="keep" type="checkbox" name="keep-sudo-password" />
      {{ t('systemd.keepPassword') }}
    </label>
  </div>
</template>

<style scoped>
.secret {
  display: grid;
  flex: 1 0 100%;
  gap: 8px;
  min-width: 0;
}

.password {
  display: grid;
  gap: 4px;
  color: var(--text-muted);
  font-size: 12px;
}

.password input {
  min-height: 32px;
}

.keep {
  display: flex;
  gap: 8px;
  align-items: center;
  font-weight: 400;
}

.keep input {
  flex: none;
  width: 16px;
  min-height: 16px;
  margin: 0;
}
</style>
