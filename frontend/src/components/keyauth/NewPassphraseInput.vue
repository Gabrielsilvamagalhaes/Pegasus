<script setup lang="ts">
import { useTemplateRef } from 'vue'
import { useFormSecret } from '../../composables/secretentry/useFormSecret'

/** One field for a passphrase, which stays in its element. */
const props = defineProps<{ label: string; name: string }>()

const field = useTemplateRef<HTMLElement>('field')
const input = useTemplateRef<HTMLInputElement>('input')
useFormSecret(field, () => ({ id: props.name, name: '' }))

/** What is typed right now. Pass it on and never keep it. */
defineExpose({ typed: () => input.value?.value ?? '' })
</script>

<template>
  <label ref="field">
    {{ label }}
    <input ref="input" type="password" :name="name" autocomplete="new-password" />
  </label>
</template>

<style scoped>
label {
  display: grid;
  gap: 6px;
}
</style>
