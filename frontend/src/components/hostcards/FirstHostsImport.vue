<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { hostServiceKey } from '../../services/hosts/hostService'
import { injectRequired } from '../../services/injectRequired'
import { useHostStore } from '../../stores/hosts/useHostStore'
import HostImportDialog from '../hostimport/HostImportDialog.vue'

/** Opens the import as soon as it is there. */
const emit = defineEmits<{ closed: [] }>()

const service = injectRequired(hostServiceKey)
const store = useHostStore()
const isOpen = ref(false)
// The dialog reads the file when it is opened, which a dialog born open is not.
onMounted(() => {
  isOpen.value = true
})
</script>

<template>
  <HostImportDialog
    v-model:open="isOpen"
    @update:open="$event || emit('closed')"
    @imported="store.load(service)"
  />
</template>
