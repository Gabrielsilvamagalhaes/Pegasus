<script setup lang="ts">
import { computed, useId, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useNewKey } from '../../composables/keyauth/useNewKey'
import { useFailureText } from '../../composables/useFailureText'
import type { SshKeyService } from '../../services/keyauth/sshKeyService'
import type { MadeKey, NewKeyKind } from '../../types/keyauth/sshKey'
import NewPassphraseFields from './NewPassphraseFields.vue'

/** What a new key is to be. The passphrase goes straight from its field to the backend. */
const props = defineProps<{ service: SshKeyService; host: string }>()
const emit = defineEmits<{ made: [key: MadeKey, hasPassphrase: boolean]; cancel: [] }>()

const kinds: readonly NewKeyKind[] = ['ed25519', 'rsa']
const codesOfName: readonly string[] = ['keyauth.file_taken', 'keyauth.name_invalid']
const { t } = useI18n()
const textOf = useFailureText()
const nameId = useId()
const secret = useTemplateRef('secret')
const { name, kind, comment, making, failure, generate } = useNewKey(props.service, props.host)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const isAboutName = computed(() => codesOfName.includes(failure.value?.code ?? ''))

async function onNewKeySubmit(): Promise<void> {
  const typed = secret.value?.read()
  if (!typed) return
  const made = await generate(typed)
  if (made) emit('made', made, typed.passphrase !== '')
}
</script>

<template>
  <form @submit.prevent="onNewKeySubmit">
    <div class="field">
      <label :for="nameId">{{ t('keyauth.make.name') }}</label>
      <div class="file">
        <span>~/.ssh/</span>
        <input :id="nameId" v-model="name" type="text" name="new-key-name" autocomplete="off" spellcheck="false" />
      </div>
      <p v-if="isAboutName" class="failure" role="alert">{{ failureText }}</p>
      <p v-else>{{ t('keyauth.make.nameNote') }}</p>
    </div>
    <fieldset>
      <legend>{{ t('keyauth.make.kind') }}</legend>
      <div class="kinds">
        <label v-for="choice in kinds" :key="choice" :class="{ checked: kind === choice }">
          <input v-model="kind" type="radio" name="new-key-kind" :value="choice" />
          <span>
            <strong>{{ t(`keyauth.make.${choice}`) }}</strong>
            <span>{{ t(`keyauth.make.${choice}Note`) }}</span>
          </span>
        </label>
      </div>
    </fieldset>
    <NewPassphraseFields ref="secret" />
    <label class="field">
      {{ t('keyauth.make.comment') }}
      <input v-model="comment" type="text" name="new-key-comment" autocomplete="off" spellcheck="false" />
      <span>{{ t('keyauth.make.commentNote') }}</span>
    </label>
    <p v-if="failureText && !isAboutName" class="failure" role="alert">{{ failureText }}</p>
    <div class="actions">
      <button type="button" class="quiet" name="cancel-new-key" @click="emit('cancel')">
        {{ t('keyauth.make.cancel') }}
      </button>
      <button type="submit" class="primary" name="generate-key" :disabled="making">
        {{ t(making ? 'keyauth.make.making' : 'keyauth.make.submit') }}
      </button>
    </div>
  </form>
</template>

<style scoped>
form,
.field {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 14px;
  color: var(--text-muted);
}

.field {
  gap: 6px;
}

.file {
  display: flex;
  gap: 6px;
  align-items: center;
}

.file,
input[name="new-key-comment"] {
  font-family: var(--font-terminal);
}

.file input {
  flex: 1;
  font-family: inherit;
}

legend {
  margin-bottom: 6px;
  padding: 0;
}

.kinds {
  display: grid;
  gap: 2px;
  padding: 4px;
  border: 1px solid var(--border);
  border-radius: 10px;
}

.kinds label {
  display: flex;
  gap: 10px;
  align-items: flex-start;
  padding: 8px 10px;
  border-radius: 7px;
}

.kinds label > span {
  display: grid;
}

.kinds .checked {
  background: var(--surface-selected);
}

strong {
  color: var(--text);
}

.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}
</style>
