<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { keyAlgorithmName } from '../../composables/keyauth/keyAlgorithm'
import { useKeyFile } from '../../composables/keyauth/useKeyFile'
import { useFailureText } from '../../composables/useFailureText'
import type { KeyAuthService } from '../../services/keyauth/keyAuthService'
import WindowIcon from '../icons/WindowIcon.vue'
import NewKeyDialog from './NewKeyDialog.vue'

/** The path of the key file: chosen with the dialog of the system, or typed. */
const props = defineProps<{ service: KeyAuthService }>()
const emit = defineEmits<{ replaced: [] }>()
const keyPath = defineModel<string>({ required: true })

const { t } = useI18n()
const textOf = useFailureText()
const { facts, failure, choose, use, check, forget } = useKeyFile(props.service, keyPath, () =>
  emit('replaced'),
)
const isMaking = ref(false)
const factsText = computed(() => {
  if (!facts.value) return ''
  const algorithm = t(`keyauth.file.algorithm.${keyAlgorithmName(facts.value.algorithm)}`)
  return t(`keyauth.file.${facts.value.hasPassphrase ? 'locked' : 'open'}`, { algorithm })
})
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const privateHalf = computed(() => failure.value?.params.private ?? '')
</script>

<template>
  <div class="key-file">
    <label for="key-path">{{ t('keyauth.section.path') }}</label>
    <div class="row">
      <input
        id="key-path"
        v-model="keyPath"
        type="text"
        name="key-path"
        autocomplete="off"
        spellcheck="false"
        @input="forget"
        @change="check"
      />
      <button type="button" name="choose-key-file" @click="choose">
        <WindowIcon name="folder" :size="15" />
        {{ t('keyauth.section.choose') }}
      </button>
      <button type="button" name="open-new-key" @click="isMaking = true">
        <WindowIcon name="key" :size="15" />
        {{ t('keyauth.section.generate') }}
      </button>
    </div>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <p v-else-if="factsText" class="facts" role="status">
      <WindowIcon name="check" />
      {{ factsText }}
    </p>
    <p v-else>{{ t('keyauth.section.hint') }}</p>
    <button
      v-if="privateHalf"
      type="button"
      class="small private"
      name="use-private-half"
      @click="use(privateHalf)"
    >
      {{ t('keyauth.file.usePrivate', { path: privateHalf }) }}
    </button>
    <NewKeyDialog v-model:open="isMaking" @use="use" />
  </div>
</template>

<style scoped>
.key-file {
  display: grid;
  gap: 6px;
  margin-top: 4px;
}

.row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

input {
  flex: 1 1 200px;
  font-family: var(--font-terminal);
}

.facts {
  display: flex;
  gap: 8px;
}

.private {
  justify-self: start;
  max-width: 100%;
  overflow-wrap: anywhere;
}
</style>
