<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useShareOffer } from '../../composables/share/useShareOffer'
import { useFailureText } from '../../composables/useFailureText'
import type { ShareService } from '../../services/share/shareService'
import type { SessionTab } from '../../types/tabs/tab'
import ShareAgentChoice from './ShareAgentChoice.vue'
import ShareTerms from './ShareTerms.vue'

const props = defineProps<{ tab: SessionTab; service: ShareService }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const { agents, chosen, canShare, failure, load, share } = useShareOffer(
  props.service,
  props.tab.sessionId,
)
const name = computed(() => props.tab.label || t('tabs.bar.target', { ...props.tab }))
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))

async function onShareClick(): Promise<void> {
  if (await share()) dialog.value?.close()
}

onMounted(() => {
  dialog.value?.showModal()
  void load()
})
</script>

<template>
  <!-- Only a click of the user opens it. Whatever they still type then goes to the
       button that shares nothing. -->
  <dialog ref="dialog" :aria-label="t('share.title', { name })" @close="emit('close')">
    <h2>{{ t('share.title', { name }) }}</h2>
    <ShareTerms />
    <ShareAgentChoice v-if="agents" v-model="chosen" :agents="agents" />
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <div class="actions">
      <button type="button" name="cancel-share" autofocus @click="dialog?.close()">
        {{ t('share.cancel') }}
      </button>
      <button type="button" name="confirm-share" :disabled="!canShare" @click="onShareClick">
        {{ t('share.confirm') }}
      </button>
    </div>
  </dialog>
</template>

<style scoped>
dialog[open] {
  display: grid;
  gap: 14px;
}

.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}

button[name='confirm-share'] {
  border-color: var(--you);
}
</style>
