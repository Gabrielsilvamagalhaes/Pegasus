<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import WindowDialog from '../window/WindowDialog.vue'

/** Tells what can go wrong in auto mode before the user turns it on for a host. */
defineProps<{ hostName: string; starts: 'now' | 'onSave' }>()
const emit = defineEmits<{ accept: [] }>()
const isOpen = defineModel<boolean>('open', { required: true })

const risks = ['changes', 'root', 'files', 'misled', 'secrets'] as const
const { t } = useI18n()
</script>

<template>
  <WindowDialog v-model:open="isOpen" :title="t('policy.autoMode.title', { host: hostName })">
    <p>{{ t('policy.autoMode.meaning') }}</p>
    <ul>
      <li v-for="risk in risks" :key="risk">
        <strong>{{ t(`policy.autoMode.risks.${risk}.name`) }}</strong>
        {{ t(`policy.autoMode.risks.${risk}.text`) }}
      </li>
    </ul>
    <p class="note">{{ t('policy.autoMode.stillYours') }}</p>
    <p class="note">{{ t('policy.autoMode.stopping') }} {{ t(`policy.autoMode.starts.${starts}`) }}</p>
    <div class="actions">
      <button type="button" name="refuse-auto-mode" @click="isOpen = false">
        {{ t('policy.autoMode.refuse') }}
      </button>
      <button type="button" class="danger" name="accept-auto-mode" @click="emit('accept')">
        {{ t('policy.autoMode.accept') }}
      </button>
    </div>
  </WindowDialog>
</template>

<style scoped>
ul {
  display: grid;
  gap: 8px;
  padding-left: 18px;
}

.note {
  color: var(--text-muted);
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  justify-content: flex-end;
}
</style>
