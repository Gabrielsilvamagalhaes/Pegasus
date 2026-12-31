<script setup lang="ts">
import { ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { KeyWish } from '../../types/keyauth/sshKey'
import NewPassphraseInput from './NewPassphraseInput.vue'

/**
 * The passphrase of a new key, typed twice. It stays in its elements: only what the two
 * have to do with each other becomes state.
 */
const { t } = useI18n()
const first = useTemplateRef('first')
const second = useTemplateRef('second')
const isTyped = ref(false)
const isDifferent = ref(false)
const keeps = ref(true)

function look(): void {
  isTyped.value = !!first.value?.typed()
  // The second one is on its way until the field is left.
  if (first.value?.typed() === second.value?.typed()) isDifferent.value = false
}

/** Null when the two are not the same, and then the fields say so. */
function read(): Pick<KeyWish, 'passphrase' | 'keepPassphrase'> | null {
  const passphrase = first.value?.typed() ?? ''
  isDifferent.value = passphrase !== second.value?.typed()
  if (isDifferent.value) return null
  return { passphrase, keepPassphrase: keeps.value && !!passphrase }
}

defineExpose({ read })
</script>

<template>
  <div class="passphrase" @input="look">
    <NewPassphraseInput
      ref="first"
      :label="t('keyauth.make.passphrase')"
      name="new-passphrase"
    />
    <NewPassphraseInput
      ref="second"
      :label="t('keyauth.make.repeat')"
      name="repeat-passphrase"
      @change="read"
    />
    <p v-if="isDifferent" class="failure" role="alert">{{ t('keyauth.make.different') }}</p>
    <label v-if="isTyped" class="keep">
      <input v-model="keeps" type="checkbox" name="keep-passphrase" />
      {{ t('keyauth.make.keep') }}
    </label>
    <p v-else>{{ t('keyauth.make.open') }}</p>
  </div>
</template>

<style scoped>
.passphrase {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px 12px;
}

p,
.keep {
  grid-column: 1 / -1;
}

.keep {
  display: flex;
  gap: 8px;
  align-items: center;
  color: var(--text);
}

@media (max-width: 480px) {
  .passphrase {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
