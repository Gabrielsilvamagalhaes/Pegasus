<script setup lang="ts">
import { inject } from 'vue'
import { databaseServiceKey } from '../../services/database/databaseService'
import { useDatabaseStore } from '../../stores/database/useDatabaseStore'
import { useSettingsStore } from '../../stores/settings/useSettingsStore'
import DatabaseEditor from './DatabaseEditor.vue'

/** The form of a connection, over the workspace while it is open. */
const service = inject(databaseServiceKey, null)
const store = useDatabaseStore()
const settings = useSettingsStore()
</script>

<template>
  <DatabaseEditor
    v-if="service && store.editing"
    :key="store.editing.connection?.id ?? 'new'"
    :inert="settings.isOpen"
    :service="service"
    :connection="store.editing.connection"
    @close="store.editing = null"
  />
</template>
