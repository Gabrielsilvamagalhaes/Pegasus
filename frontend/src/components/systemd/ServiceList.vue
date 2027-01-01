<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { groupServices, type ServiceGroup, serviceName } from '../../composables/systemd/serviceGroups'
import { useServiceActions } from '../../composables/systemd/useServiceActions'
import { useProgramTab } from '../../composables/tabs/useProgramTab'
import type { SystemdService } from '../../services/systemd/systemdService'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useSystemdPanelStore } from '../../stores/systemd/useSystemdPanelStore'
import type { ServiceSearch, SystemdOverview, SystemdUnit } from '../../types/systemd/systemd'
import type { SessionTab } from '../../types/tabs/tab'
import PanelFailure from '../window/PanelFailure.vue'
import ServiceFilter from './ServiceFilter.vue'
import ServiceGroupBox from './ServiceGroupBox.vue'
import ServiceRow from './ServiceRow.vue'

/** The services of a server, and what the user can do to them. */
const props = defineProps<{
  overview: SystemdOverview
  tab: SessionTab
  service: SystemdService
  terminal: TerminalService
  clipboard: TerminalClipboard
  refresh: () => Promise<void>
  /** How often the user asked to read again. */
  looks: number
}>()

const { t } = useI18n()
const panel = useSystemdPanelStore()
const search = ref<ServiceSearch>({ text: '', state: null })
const groups = computed(() => groupServices(props.overview.services, search.value))
/** The ones of the system are many, and seldom what somebody looks for. */
const shut = reactive(new Set<ServiceGroup['id']>(['system']))
const isSearching = computed(() => search.value.text.trim() !== '' || search.value.state !== null)
const openTab = useProgramTab(props.terminal, {
  tab: () => props.tab,
  closePanel: () => panel.close(),
})
const actions = useServiceActions(props.service, {
  sessionId: () => props.tab.sessionId,
  refresh: () => props.refresh(),
  openLogs,
})
const { working, crashes, question, failed, isDenied } = actions
watch(() => props.looks, actions.forgetCrashes)
const mayAct = computed(() => props.overview.mayAct && !isDenied.value)
const emptyText = computed(() => {
  if (groups.value.length) return ''
  return t(props.overview.services.length ? 'systemd.noMatch' : 'systemd.empty')
})

function openLogs(item: SystemdUnit): Promise<void> {
  const name = serviceName(item)
  return openTab({ kind: 'service-logs', name }, (beside, size) =>
    props.service.followLogs(beside, item.unit, name, size),
  )
}

function onGroupToggle(id: ServiceGroup['id']): void {
  if (!shut.delete(id)) shut.add(id)
}
</script>

<template>
  <div class="list">
    <ServiceFilter
      v-if="overview.services.length"
      v-model="search"
      :services="overview.services"
    />
    <p v-if="!mayAct" class="denied">{{ t('systemd.denied', { user: tab.user }) }}</p>
    <PanelFailure
      v-if="failed"
      name="services"
      :title="t(`systemd.failed.${failed.asked}`, { name: serviceName(failed) })"
      :dismiss-label="t('systemd.dismiss')"
      :failure="failed.failure"
      @dismiss="failed = null"
    />
    <p v-if="emptyText">{{ emptyText }}</p>
    <ServiceGroupBox
      v-for="group in groups"
      :key="group.id"
      :group="group"
      :open="isSearching || !shut.has(group.id)"
      @toggle="onGroupToggle(group.id)"
    >
      <ServiceRow
        v-for="item in group.shown"
        :key="item.unit"
        :service="item"
        :user="tab.user"
        :may-act="mayAct"
        :may-save="!!tab.hostId"
        :working="working.get(item.unit)"
        :crash="crashes.get(item.unit)"
        :question="question?.unit === item.unit ? question : null"
        @ask="(action) => actions.ask(action, item)"
        @answer="(typed) => actions.answer(typed)"
        @cancel="question = null"
        @logs="actions.followLogs(item)"
        @copy="(text) => clipboard.write(text)"
      />
    </ServiceGroupBox>
  </div>
</template>

<style scoped src="../docker/dockerList.css"></style>
