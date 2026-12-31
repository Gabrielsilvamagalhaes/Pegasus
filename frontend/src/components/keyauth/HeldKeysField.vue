<script setup lang="ts">
import { computed, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHeldKeys } from '../../composables/keyauth/useHeldKeys'
import { useKeyKindText } from '../../composables/keyauth/useKeyKindText'
import { useFailureText } from '../../composables/useFailureText'
import { injectRequired } from '../../services/injectRequired'
import { userAgentServiceKey } from '../../services/keyauth/userAgentService'
import type { HeldKeyChoice } from '../../types/keyauth/sshKey'
import WindowIcon from '../icons/WindowIcon.vue'
import HeldKeyRow from './HeldKeyRow.vue'

/** The key of ssh-agent that a host uses: any it holds, or a chosen one. */
const chosen = defineModel<HeldKeyChoice>({ required: true })

/** Many servers hang up after six tries, and one may go to another method. */
const safeTries = 5
const { t } = useI18n()
const textOf = useFailureText()
const kindOf = useKeyKindText()
const titleId = useId()
const { keys, failure, reading, read } = useHeldKeys(injectRequired(userAgentServiceKey))

const count = computed(() => keys.value?.length ?? 0)
const title = computed(() =>
  keys.value ? t('keyauth.agent.count', count.value) : t('keyauth.agent.unread'),
)
const readText = computed(() => t(reading.value ? 'keyauth.agent.reading' : 'keyauth.agent.read'))
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
/** The choice stays when its key is gone: no other key takes its place. */
const isGone = computed(() => {
  const { fingerprint } = chosen.value
  return !!fingerprint && !!keys.value?.every((key) => key.fingerprint !== fingerprint)
})
const isEmpty = computed(() => keys.value !== null && !count.value)
const hasTooMany = computed(() => !chosen.value.fingerprint && count.value > safeTries)
const nameOf = (key: HeldKeyChoice) => key.name || t('keyauth.agent.nameless')
</script>

<template>
  <div class="held-keys">
    <div class="heading">
      <span :id="titleId">{{ title }}</span>
      <button type="button" class="small quiet" name="read-held-keys" :disabled="reading" @click="read">
        <WindowIcon name="refresh" />
        {{ readText }}
      </button>
    </div>
    <div v-if="count || isGone" class="keys" role="radiogroup" :aria-labelledby="titleId">
      <HeldKeyRow
        v-if="isGone"
        :label="nameOf(chosen)"
        :note="t('keyauth.agent.gone')"
        warns
        checked
      />
      <HeldKeyRow
        :label="t('keyauth.agent.any')"
        :note="t('keyauth.agent.anyNote')"
        :checked="!chosen.fingerprint"
        @choose="chosen = { fingerprint: '', name: '' }"
      />
      <HeldKeyRow
        v-for="key in keys"
        :key="key.fingerprint"
        :label="nameOf(key)"
        :note="kindOf(key)"
        :fingerprint="key.fingerprint"
        :checked="key.fingerprint === chosen.fingerprint"
        @choose="chosen = { fingerprint: key.fingerprint, name: key.name }"
      />
    </div>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <p v-if="hasTooMany" class="many" role="status">
      <WindowIcon name="warning" />
      {{ t('keyauth.agent.many', { count }) }}
    </p>
    <div v-if="isEmpty" class="empty">
      <span>{{ t('keyauth.agent.addOne') }}</span>
      <code>ssh-add ~/.ssh/id_ed25519</code>
      <span>{{ t('keyauth.agent.readAfter') }}</span>
    </div>
    <p v-else-if="count">{{ t('keyauth.agent.note') }}</p>
  </div>
</template>

<style scoped>
.held-keys {
  display: grid;
  gap: 6px;
  min-width: 0;
  margin-top: 4px;
}

.heading {
  display: flex;
  gap: 8px;
  align-items: center;
  justify-content: space-between;
  min-height: 28px;
}

.keys {
  display: grid;
  gap: 2px;
  max-height: 320px;
  padding: 4px;
  overflow-y: auto;
  border: 1px solid var(--border);
  border-radius: 10px;
}

.many {
  display: flex;
  gap: 8px;
  color: var(--text);
}

.empty {
  display: grid;
  gap: 4px;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: 10px;
}

code {
  color: var(--text);
  font-family: var(--font-terminal);
  overflow-wrap: anywhere;
  user-select: text;
}
</style>
