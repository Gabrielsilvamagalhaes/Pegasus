<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ForwardForm } from '../../composables/forward/useForwardForm'
import { useFailureText } from '../../composables/useFailureText'

const props = defineProps<{ form: ForwardForm }>()

const { t } = useI18n()
const textOf = useFailureText()
const names = ['label', 'localPort', 'remoteHost', 'remotePort'] as const
const editing = computed(() => props.form.editing.value !== null)
const failureText = computed(() =>
  props.form.failure.value ? textOf(props.form.failure.value) : '',
)
</script>

<template>
  <!-- novalidate: the message names the received value, the browser would not. -->
  <form novalidate @submit.prevent="form.submit()">
    <label v-for="name in names" :key="name">
      {{ t(`forward.form.${name}`) }}
      <input v-model="form.fields[name]" :name="name" autocomplete="off" />
    </label>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <div>
      <button type="submit">{{ t(editing ? 'forward.form.save' : 'forward.form.add') }}</button>
      <button v-if="editing" type="button" name="cancel-forward" @click="form.reset()">
        {{ t('forward.form.cancel') }}
      </button>
    </div>
  </form>
</template>

<style scoped>
form {
  display: grid;
  gap: 10px;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
}

label {
  display: grid;
  gap: 6px;
  color: var(--text-muted);
}

p,
div {
  display: flex;
  gap: 10px;
  grid-column: 1 / -1;
}
</style>
