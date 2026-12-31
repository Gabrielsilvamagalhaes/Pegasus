<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { hostFormSubjectKey } from '../../composables/hosts/useHostForm'
import { injectRequired } from '../../services/injectRequired'
import { sshKeyServiceKey } from '../../services/keyauth/sshKeyService'
import type { MadeKey } from '../../types/keyauth/sshKey'
import WindowDialog from '../window/WindowDialog.vue'
import MadeKeyPanel from './MadeKeyPanel.vue'
import NewKeyForm from './NewKeyForm.vue'

/** Makes a key for the host of the form, and offers to put it on the server. */
const emit = defineEmits<{ use: [path: string] }>()
const isOpen = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const service = injectRequired(sshKeyServiceKey)
const subject = injectRequired(hostFormSubjectKey)
const made = shallowRef<{ key: MadeKey; hasPassphrase: boolean } | null>(null)
const title = computed(() => t(made.value ? 'keyauth.made.title' : 'keyauth.make.title'))

watch(isOpen, (open) => {
  if (open) made.value = null
})

function onUseClick(path: string): void {
  isOpen.value = false
  emit('use', path)
}
</script>

<template>
  <!-- Outside the form of the host, where Enter would save it. -->
  <Teleport to="body">
    <WindowDialog v-model:open="isOpen" :title="title">
      <template v-if="isOpen">
        <MadeKeyPanel
          v-if="made"
          :made="made.key"
          :has-passphrase="made.hasPassphrase"
          :service="service"
          :subject="subject"
          @use="onUseClick(made.key.path)"
        />
        <NewKeyForm
          v-else
          :service="service"
          :host="subject.name()"
          @made="(key, hasPassphrase) => (made = { key, hasPassphrase })"
          @cancel="isOpen = false"
        />
      </template>
    </WindowDialog>
  </Teleport>
</template>
