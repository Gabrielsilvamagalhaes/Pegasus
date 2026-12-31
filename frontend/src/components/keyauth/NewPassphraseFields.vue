<script setup lang="ts">
import { ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { KeyWish } from '../../types/keyauth/sshKey'

/**
 * The passphrase of a new key, typed twice. It stays in its elements: only what the two
 * have to do with each other becomes state.
 */
const { t } = useI18n()
const first = useTemplateRef<HTMLInputElement>('first')
const second = useTemplateRef<HTMLInputElement>('second')
const isTyped = ref(false)
const isDifferent = ref(false)
const keeps = ref(true)

function look(): void {
  isTyped.value = !!first.value?.value
  // The second one is on its way until the field is left.
  if (first.value?.value === second.value?.value) isDifferent.value = false
}

/** Null when the two are not the same, and then the fields say so. */
function read(): Pick<KeyWish, 'passphrase' | 'keepPassphrase'> | null {
  const passphrase = first.value?.value ?? ''
  isDifferent.value = passphrase !== second.value?.value
  if (isDifferent.value) return null
  return { passphrase, keepPassphrase: keeps.value && !!passphrase }
}

defineExpose({ read })
</script>

<template>
  <div class="passphrase" @input="look">
    <label>
      {{ t('keyauth.make.passphrase') }}
      <input ref="first" type="password" name="new-passphrase" autocomplete="new-password" />
    </label>
    <label>
      {{ t('keyauth.make.repeat') }}
      <input
        ref="second"
        type="password"
        name="repeat-passphrase"
        autocomplete="new-password"
        @change="read"
      />
    </label>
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

label {
  display: grid;
  gap: 6px;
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
