import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import {
  agentChange,
  FakeAgentChangesService,
} from '../../../services/agentchanges/__tests__/FakeAgentChangesService'
import { agentChangesServiceKey } from '../../../services/agentchanges/agentChangesService'
import {
  approvalRequest,
  FakeApprovalService,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { approvalServiceKey } from '../../../services/approval/approvalService'
import { auditEntry, FakeAuditService } from '../../../services/audit/__tests__/FakeAuditService'
import { auditServiceKey } from '../../../services/audit/auditService'
import { FakeMonitoringService } from '../../../services/monitoring/__tests__/FakeMonitoringService'
import { monitoringServiceKey } from '../../../services/monitoring/monitoringService'
import { FakeServerAlertService } from '../../../services/serveralert/__tests__/FakeServerAlertService'
import { serverAlertServiceKey } from '../../../services/serveralert/serverAlertService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { FakeTrayService } from '../../../services/tray/__tests__/FakeTrayService'
import { trayServiceKey } from '../../../services/tray/trayService'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import ServerAlertSection from '../../serveralert/ServerAlertSection.vue'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TabBar from '../../tabs/TabBar.vue'
import ViewLayer from '../../tabs/ViewLayer.vue'
import ActivityMenu from '../ActivityMenu.vue'

/** The menu, the tabs and the views, over a tab of the user and two of the agent. */
export async function mountActivity() {
  const approvals = new FakeApprovalService([approvalRequest('ls', { sessionId: 'a' })])
  const agentChanges = new FakeAgentChangesService([agentChange()])
  const audit = new FakeAuditService([auditEntry()])
  const monitoring = new FakeMonitoringService()
  const serverAlerts = new FakeServerAlertService()
  const tray = new FakeTrayService()
  const { terminal, provide } = terminalFakes()
  const pinia = createPinia()
  setActivePinia(pinia)
  const services = {
    ...provide,
    [approvalServiceKey as symbol]: approvals,
    [agentChangesServiceKey as symbol]: agentChanges,
    [auditServiceKey as symbol]: audit,
    [monitoringServiceKey as symbol]: monitoring,
    [serverAlertServiceKey as symbol]: serverAlerts,
    [trayServiceKey as symbol]: tray,
  }
  const window = defineComponent(() => () => [
    h(ActivityMenu),
    h(TabBar),
    h(ViewLayer),
    h(ServerAlertSection),
  ])
  const wrapper = mount(window, {
    global: { plugins: [pinia, createTranslations()], provide: services },
    attachTo: document.body,
  })
  const tabs = useTabStore()
  tabs.activate(tabs.adopt(terminal, liveSession('mine', { label: 'web-1' })))
  tabs.adopt(terminal, liveSession('a', { opener: 'agent', label: 'web-1' }))
  tabs.adopt(terminal, liveSession('b', { opener: 'agent', label: 'db-1', address: '10.0.0.2' }))
  await flushPromises()
  const click = async (selector: string) => {
    await wrapper.get(selector).trigger('click')
    await flushPromises()
  }
  const open = async (item: string) => {
    await click('[name=toggle-activity]')
    await click(`[role=menuitem][name="${item}"]`)
  }
  return {
    wrapper,
    approvals,
    agentChanges,
    audit,
    monitoring,
    serverAlerts,
    tray,
    terminal,
    tabs,
    click,
    open,
  }
}
