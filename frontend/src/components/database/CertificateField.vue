<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import { readCallFailure } from '../../services/callFailure'
import type { DatabaseService } from '../../services/database/databaseService'

/** The file of the certificate that vouches for a server, typed or chosen. */
const props = defineProps<{ service: DatabaseService }>()
const path = defineModel<string>({ required: true })
const emit = defineEmits<{ chosen: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const failureText = ref('')

async function onChooseClick(): Promise<void> {
  failureText.value = ''
  try {
    const chosen = await props.service.chooseCertificate()
    if (!chosen) return
    path.value = chosen
    emit('chosen')
  } catch (error) {
    failureText.value = textOf(readCallFailure(error))
  }
}
</script>

<template>
  <div class="certificate">
    <label>
      <span>{{ t('database.form.certificate') }}</span>
      <input v-model="path" name="database-certificate" spellcheck="false" />
    </label>
    <button type="button" name="choose-certificate" @click="onChooseClick">
      {{ t('database.form.chooseFile') }}
    </button>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </div>
</template>

<style scoped>
.certificate {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 8px;
  align-items: end;
}

label {
  display: grid;
  gap: 6px;
}

label > span {
  font-weight: 600;
}

p {
  grid-column: 1 / -1;
}
</style>
