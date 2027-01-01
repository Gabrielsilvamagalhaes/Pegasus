<script setup lang="ts">
import { ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { typedPort } from '../../composables/serverports/typedPort'
import type { ServerPort } from '../../types/serverports/serverPort'

/** Opens a port by its number, also one that the list does not have. */
const props = defineProps<{ listening: readonly ServerPort[] }>()
const emit = defineEmits<{ open: [port: ServerPort] }>()

const { t } = useI18n()
const id = useId()
const text = ref('')
const isWrong = ref(false)

function onSubmit(): void {
  const port = typedPort(text.value, props.listening)
  isWrong.value = !port
  if (!port) return
  text.value = ''
  emit('open', port)
}
</script>

<template>
  <form novalidate @submit.prevent="onSubmit">
    <label :for="id">{{ t('serverports.another') }}</label>
    <input
      :id="id"
      v-model="text"
      name="port-number"
      inputmode="numeric"
      maxlength="5"
      autocomplete="off"
      placeholder="4000"
      :aria-invalid="isWrong"
      :aria-describedby="isWrong ? `${id}-wrong` : undefined"
      @input="isWrong = false"
    >
    <button type="submit" class="small" name="open-port-number">{{ t('serverports.open') }}</button>
    <p v-if="isWrong" :id="`${id}-wrong`" class="failure" role="alert">
      {{ t('serverports.wrongNumber') }}
    </p>
  </form>
</template>

<style scoped>
form {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 8px;
  align-items: center;
  padding: 10px 10px 6px 14px;
  border-top: 1px solid var(--border);
}

label {
  flex: 1;
}

input {
  width: 64px;
  min-height: 28px;
  padding: 0 8px;
  font: 400 12px / 1.4 var(--font-terminal);
}

input[aria-invalid='true'] {
  border-color: var(--danger);
}

p {
  flex: 1 0 100%;
  font-size: 12px;
}
</style>
