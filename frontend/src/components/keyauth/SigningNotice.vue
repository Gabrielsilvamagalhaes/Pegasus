<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useSigningWait } from '../../composables/keyauth/useSigningWait'
import { useTopModalDialog } from '../../composables/panic/useTopModalDialog'
import { injectRequired } from '../../services/injectRequired'
import { userAgentServiceKey } from '../../services/keyauth/userAgentService'

/**
 * Says that ssh-agent waits for the user, whoever opened the connection. A modal dialog
 * takes the clicks of the window, so the notice moves into it.
 */
const { t } = useI18n()
const { waiting, cancel } = useSigningWait(injectRequired(userAgentServiceKey))
const dialog = useTopModalDialog()
</script>

<template>
  <Teleport :to="dialog ?? 'body'" :disabled="!dialog">
    <div v-if="waiting" class="signing" :class="{ inside: dialog }" role="status">
      <span class="what">
        <strong>{{ t('keyauth.agent.waiting') }}</strong>
        <span>{{ t('keyauth.agent.waitingNote') }}</span>
      </span>
      <button type="button" class="small" name="cancel-signing" @click="cancel">
        {{ t('keyauth.agent.cancel') }}
      </button>
    </div>
  </Teleport>
</template>

<style scoped>
.signing {
  display: flex;
  gap: 12px;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
}

/* Above the content of the dialog, which scrolls without it. */
.inside {
  flex: none;
  order: -1;
  padding: 12px 20px;
}

.what {
  display: grid;
  gap: 2px;
  min-width: 0;
}

.what span {
  color: var(--text-muted);
}
</style>
