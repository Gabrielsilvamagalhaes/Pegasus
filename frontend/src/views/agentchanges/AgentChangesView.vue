<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AgentChangeDetail from '../../components/agentchanges/AgentChangeDetail.vue'
import AgentChangeRow from '../../components/agentchanges/AgentChangeRow.vue'
import ChangedSinceDialog from '../../components/agentchanges/ChangedSinceDialog.vue'
import DeleteVersionsDialog from '../../components/agentchanges/DeleteVersionsDialog.vue'
import HostFilter from '../../components/agentchanges/HostFilter.vue'
import TurnFailedDialog from '../../components/agentchanges/TurnFailedDialog.vue'
import WindowIcon from '../../components/icons/WindowIcon.vue'
import ViewFrame from '../../components/tabs/ViewFrame.vue'
import { useAgentChanges } from '../../composables/agentchanges/useAgentChanges'
import { useChangeTurn } from '../../composables/agentchanges/useChangeTurn'
import { useFailureText } from '../../composables/useFailureText'
import type { AgentChangesService } from '../../services/agentchanges/agentChangesService'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useViewTabStore } from '../../stores/tabs/useViewTabStore'
import type { AgentChange } from '../../types/agentchanges/agentChange'

/** The files that agents changed, each with its difference and the way to undo it. */
const props = defineProps<{ service: AgentChangesService; shown: boolean }>()

const { t } = useI18n()
const textOf = useFailureText()
const hostStore = useHostStore()
const tabs = useTabStore()
const views = useViewTabStore()
const { changes, total, hosts, hostId, selected, isRead, failure, select, reload } =
  useAgentChanges(props.service)
const turning = useChangeTurn(props.service)
const { isBusy } = turning
/** In a narrow window the difference takes the place of the list. */
const isDetailInFront = ref(false)
const isDeleting = ref(false)

// Whether a change can be undone depends on the hosts and on what is connected.
watch(
  () => [props.shown, hostStore.hosts, tabs.tabs.map(({ tabId, endReason }) => [tabId, endReason])],
  () => {
    if (props.shown) void reload()
  },
)

function onRowSelect(id: number): void {
  select(id)
  isDetailInFront.value = true
}

function onConnect(change: AgentChange): void {
  const host = hostStore.hosts.find(({ id }) => id === change.hostId)
  if (host) hostStore.requestConnect(host)
}
</script>

<template>
  <ViewFrame :title="t('agentchanges.title')" :detail="t('agentchanges.subtitle')">
    <template #actions>
      <button type="button" class="quiet" name="open-audit" @click="views.open({ kind: 'audit' })">
        {{ t('agentchanges.openAudit') }}
      </button>
      <HostFilter v-if="hosts.length" v-model="hostId" :hosts="hosts" />
    </template>
    <p v-if="failure" class="failure" role="alert">{{ textOf(failure) }}</p>
    <p v-if="isRead && !total">{{ t('agentchanges.empty') }}</p>
    <div v-if="selected" class="panes" :class="{ detail: isDetailInFront }">
      <div class="list">
        <ul :aria-label="t('agentchanges.list')">
          <AgentChangeRow
            v-for="change in changes"
            :key="change.id"
            :change="change"
            :selected="change.id === selected.id"
            @select="onRowSelect(change.id)"
          />
        </ul>
        <p class="kept">
          {{ t('agentchanges.kept') }}
          <button type="button" class="quiet" name="ask-delete-versions" @click="isDeleting = true">
            {{ t('agentchanges.delete.open') }}
          </button>
        </p>
      </div>
      <div class="shown">
        <button type="button" class="quiet back" name="all-changes" @click="isDetailInFront = false">
          <WindowIcon name="chevronLeft" :size="14" />
          {{ t('agentchanges.back') }}
        </button>
        <AgentChangeDetail
          :service="service"
          :change="selected"
          :busy="isBusy"
          @turn="turning.turn(selected)"
          @connect="onConnect(selected)"
        />
      </div>
    </div>
    <ChangedSinceDialog :turning="turning" />
    <TurnFailedDialog :turning="turning" @connect="onConnect" />
    <DeleteVersionsDialog v-model:open="isDeleting" :service="service" :count="total" />
  </ViewFrame>
</template>

<style scoped src="./agentChangesView.css"></style>
