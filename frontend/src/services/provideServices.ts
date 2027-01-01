import { Browser, Clipboard, Events, Window } from '@wailsio/runtime'
import type { App } from 'vue'
import * as agentBridgeBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/agentbridgeservice'
import * as agentChangesBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/agentchangesservice'
import * as agentClientsBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/agentclientsservice'
import * as agentsMdBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/agentsmdservice'
import * as approvalBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/approvalservice'
import * as attachmentBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/attachmentservice'
import * as auditBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/auditservice'
import * as chatAgentsBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/chatagentsservice'
import * as chatOutcomeBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/chatoutcomeservice'
import * as chatBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/chatservice'
import * as claudeCodeBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/claudecodeservice'
import * as commandHistoryBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/commandhistoryservice'
import * as commandStatusBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/commandstatusservice'
import * as controlBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/controlservice'
import * as databaseBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/databaseservice'
import * as dictationBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/dictationservice'
import * as dockerBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/dockerservice'
import * as filesBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/filesservice'
import * as folderCopyBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/foldercopyservice'
import * as forwardBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/forwardservice'
import * as hostIconBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/hosticonservice'
import * as hostImportBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/hostimportservice'
import * as hostKeyBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/hostkeyservice'
import * as hostBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/hostservice'
import * as hostTrialBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/hosttrialservice'
import * as keyAuthBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/keyauthservice'
import * as lastConnectionBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/lastconnectionservice'
import * as monitoringBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/monitoringservice'
import * as panicBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/panicservice'
import * as policyBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/policyservice'
import * as queryBookBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/querybookservice'
import * as reconnectBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/reconnectservice'
import * as serverAlertBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/serveralertservice'
import * as serverPortsBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/serverportsservice'
import * as shareBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/shareservice'
import * as shellIntegrationBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/shellintegrationservice'
import * as sshKeyBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/sshkeyservice'
import * as sudoBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/sudoservice'
import * as systemdBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/systemdservice'
import * as terminalBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/terminalservice'
import * as trayBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/trayservice'
import * as updateBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/updateservice'
import * as userAgentBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/useragentservice'
import * as vaultBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/vaultservice'
import * as windowCloseBindings from '../../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/windowcloseguard'
import { agentAccessServiceKey } from './agentaccess/agentAccessService'
import { createWailsAgentAccessService } from './agentaccess/wailsAgentAccessService'
import { agentChangesServiceKey } from './agentchanges/agentChangesService'
import { createWailsAgentChangesService } from './agentchanges/wailsAgentChangesService'
import { agentClientsServiceKey } from './agentclients/agentClientsService'
import { createWailsAgentClientsService } from './agentclients/wailsAgentClientsService'
import { agentsMdServiceKey } from './agentsmd/agentsMdService'
import { createWailsAgentsMdService } from './agentsmd/wailsAgentsMdService'
import { agentTabServiceKey, createWailsAgentTabService } from './agenttab/agentTabService'
import { approvalServiceKey } from './approval/approvalService'
import { createWailsApprovalService } from './approval/wailsApprovalService'
import { auditServiceKey } from './audit/auditService'
import { createWailsAuditService } from './audit/wailsAuditService'
import { attachmentServiceKey } from './chat/attachmentService'
import { chatEngineStorageKey, createLocalChatEngineStorage } from './chat/chatEngineStorage'
import { chatServiceKey } from './chat/chatService'
import { createWailsAttachmentService } from './chat/wailsAttachmentService'
import { createWailsChatService } from './chat/wailsChatService'
import {
  agentPlacesStorageKey,
  createLocalAgentPlacesStorage,
} from './chatagents/agentPlacesStorage'
import { agentsBarStorageKey, createLocalAgentsBarStorage } from './chatagents/agentsBarStorage'
import { chatAgentsServiceKey } from './chatagents/chatAgentsService'
import { createWailsChatAgentsService } from './chatagents/wailsChatAgentsService'
import { chatOutcomeServiceKey } from './chatoutcome/chatOutcomeService'
import { createWailsChatOutcomeService } from './chatoutcome/wailsChatOutcomeService'
import { claudeCodeServiceKey } from './claudecode/claudeCodeService'
import { createWailsClaudeCodeService } from './claudecode/wailsClaudeCodeService'
import { commandHistoryServiceKey } from './commandhistory/commandHistoryService'
import { createWailsCommandHistoryService } from './commandhistory/wailsCommandHistoryService'
import { commandStatusServiceKey } from './commandstatus/commandStatusService'
import { createWailsCommandStatusService } from './commandstatus/wailsCommandStatusService'
import { credentialServiceKey } from './credentials/credentialService'
import { createWailsCredentialService } from './credentials/wailsCredentialService'
import { loadCodeMirrorSql, loadMysqlPainter } from './database/codemirror/loadCodeMirrorSql'
import { databaseServiceKey } from './database/databaseService'
import { queryBookServiceKey } from './database/queryBookService'
import { sqlEditorKey } from './database/sqlEditor'
import { sqlPainterKey } from './database/sqlPainter'
import { createWailsDatabaseService } from './database/wailsDatabaseService'
import { createWailsQueryBookService } from './database/wailsQueryBookService'
import {
  createLocalDictationPreferencesStorage,
  dictationPreferencesStorageKey,
} from './dictation/dictationPreferencesStorage'
import { dictationServiceKey } from './dictation/dictationService'
import { createWailsDictationService } from './dictation/wailsDictationService'
import { dockerServiceKey } from './docker/dockerService'
import { createWailsDockerService } from './docker/wailsDockerService'
import { loadCodeMirrorKit } from './files/codemirror/loadCodeMirrorKit'
import { editorKitKey } from './files/editorKit'
import { filesServiceKey } from './files/filesService'
import { fileIconSetKey } from './files/icons/fileIconSet'
import { createLocalFileIconStorage, fileIconStorageKey } from './files/icons/fileIconStorage'
import { loadMaterialIcons } from './files/icons/loadMaterialIcons'
import { createWailsFilesService } from './files/wailsFilesService'
import { folderCopyServiceKey } from './foldercopy/folderCopyService'
import { createWailsFolderCopyService } from './foldercopy/wailsFolderCopyService'
import { createLocalFontStorage, fontStorageKey } from './fonts/fontStorage'
import { forwardServiceKey } from './forward/forwardService'
import { createWailsForwardService } from './forward/wailsForwardService'
import { createLocalGlassLookStorage, glassLookStorageKey } from './glass/glassLookStorage'
import { createGlassPainterKey, createWebglGlassPainter } from './glass/glassPainter'
import { lastConnectionServiceKey } from './hostcards/lastConnectionService'
import { createWailsLastConnectionService } from './hostcards/wailsLastConnectionService'
import { drawIconImage } from './hosticons/drawIconImage'
import { hostIconServiceKey } from './hosticons/hostIconService'
import { createWailsHostIconService } from './hosticons/wailsHostIconService'
import { hostImportServiceKey } from './hostimport/hostImportService'
import { createWailsHostImportService } from './hostimport/wailsHostImportService'
import { hostKeyServiceKey } from './hostkey/hostKeyService'
import { createWailsHostKeyService } from './hostkey/wailsHostKeyService'
import { hostServiceKey } from './hosts/hostService'
import { createWailsHostService } from './hosts/wailsHostService'
import { hostTrialServiceKey } from './hosttrial/hostTrialService'
import { createWailsHostTrialService } from './hosttrial/wailsHostTrialService'
import { keyAuthServiceKey } from './keyauth/keyAuthService'
import { sshKeyServiceKey } from './keyauth/sshKeyService'
import { userAgentServiceKey } from './keyauth/userAgentService'
import { createWailsKeyAuthService } from './keyauth/wailsKeyAuthService'
import { createWailsSshKeyService } from './keyauth/wailsSshKeyService'
import { createWailsUserAgentService } from './keyauth/wailsUserAgentService'
import { createLocalLastTabsStorage, lastTabsStorageKey } from './lasttabs/lastTabsStorage'
import { monitoringServiceKey } from './monitoring/monitoringService'
import { createWailsMonitoringService } from './monitoring/wailsMonitoringService'
import { createLocalOpeningStorage, openingStorageKey } from './opening/openingStorage'
import { createWindowOpening, windowOpeningKey } from './opening/windowOpening'
import { panicServiceKey } from './panic/panicService'
import { createWailsPanicService } from './panic/wailsPanicService'
import { policyServiceKey } from './policy/policyService'
import { createWailsPolicyService } from './policy/wailsPolicyService'
import {
  autoReconnectStorageKey,
  createLocalAutoReconnectStorage,
} from './reconnect/autoReconnectStorage'
import { createBrowserNetworkStatus, networkStatusKey } from './reconnect/networkStatus'
import { reconnectServiceKey } from './reconnect/reconnectService'
import { createWailsReconnectService } from './reconnect/wailsReconnectService'
import { serverAlertServiceKey } from './serveralert/serverAlertService'
import { createWailsServerAlertService } from './serveralert/wailsServerAlertService'
import { serverPortsServiceKey } from './serverports/serverPortsService'
import { createWailsServerPortsService } from './serverports/wailsServerPortsService'
import { shareServiceKey } from './share/shareService'
import { createWailsShareService } from './share/wailsShareService'
import { shellIntegrationServiceKey } from './shellintegration/shellIntegrationService'
import { createWailsShellIntegrationService } from './shellintegration/wailsShellIntegrationService'
import { createLocalShortcutStorage, shortcutStorageKey } from './shortcuts/shortcutStorage'
import { sudoServiceKey } from './sudo/sudoService'
import { createWailsSudoService } from './sudo/wailsSudoService'
import { systemdServiceKey } from './systemd/systemdService'
import { createWailsSystemdService } from './systemd/wailsSystemdService'
import { createWailsWindowCloseService, windowCloseServiceKey } from './tabs/windowCloseService'
import { takeoverServiceKey } from './takeover/takeoverService'
import { createWailsTakeoverService } from './takeover/wailsTakeoverService'
import { createLocalFontSizeStorage, fontSizeStorageKey } from './terminal/fontSizeStorage'
import { createWailsTerminalClipboard, terminalClipboardKey } from './terminal/terminalClipboard'
import {
  createLocalTerminalPreferencesStorage,
  terminalPreferencesStorageKey,
} from './terminal/terminalPreferencesStorage'
import { terminalScreenKey } from './terminal/terminalScreen'
import { terminalServiceKey } from './terminal/terminalService'
import { createWailsTerminalService } from './terminal/wailsTerminalService'
import { openXtermScreen } from './terminal/xtermScreen'
import { createLocalThemeStorage, themeStorageKey } from './themes/themeStorage'
import { trayServiceKey } from './tray/trayService'
import { createWailsTrayService } from './tray/wailsTrayService'
import { updateServiceKey } from './update/updateService'
import { createWailsUpdateService } from './update/wailsUpdateService'
import { chatWidthStorageKey, createLocalChatWidthStorage } from './window/chatWidthStorage'
import { createLocalDockerWidthStorage, dockerWidthStorageKey } from './window/dockerWidthStorage'
import { createLocalEditorShareStorage, editorShareStorageKey } from './window/editorShareStorage'
import { createWailsLinkOpener, linkOpenerKey } from './window/linkOpener'
import {
  createLocalSystemdWidthStorage,
  systemdWidthStorageKey,
} from './window/systemdWidthStorage'
import { createWailsWindowFrame, windowFrameKey } from './window/windowFrame'

/**
 * Provides every service to the components. This is the only module that
 * imports the generated bindings. A feature adds one line here and keeps the
 * rest in its own files (docs/adr/0001).
 *
 * @example provideServices(createApp(App))
 */
export function provideServices(app: App): void {
  app.provide(terminalServiceKey, createWailsTerminalService(terminalBindings, Events))
  app.provide(terminalScreenKey, openXtermScreen)
  app.provide(hostServiceKey, createWailsHostService(hostBindings))
  app.provide(
    lastConnectionServiceKey,
    createWailsLastConnectionService(lastConnectionBindings, Events),
  )
  app.provide(databaseServiceKey, createWailsDatabaseService(databaseBindings, Events))
  app.provide(sqlEditorKey, loadCodeMirrorSql)
  app.provide(sqlPainterKey, loadMysqlPainter)
  app.provide(queryBookServiceKey, createWailsQueryBookService(queryBookBindings))
  app.provide(dictationServiceKey, createWailsDictationService(dictationBindings, Events))
  app.provide(
    dictationPreferencesStorageKey,
    createLocalDictationPreferencesStorage(window.localStorage, navigator.language),
  )
  app.provide(dockerServiceKey, createWailsDockerService(dockerBindings))
  app.provide(systemdServiceKey, createWailsSystemdService(systemdBindings))
  app.provide(hostImportServiceKey, createWailsHostImportService(hostImportBindings))
  app.provide(filesServiceKey, createWailsFilesService(filesBindings, Events))
  app.provide(editorKitKey, loadCodeMirrorKit)
  app.provide(fileIconSetKey, loadMaterialIcons)
  app.provide(fileIconStorageKey, createLocalFileIconStorage(window.localStorage))
  app.provide(fontStorageKey, createLocalFontStorage(window.localStorage))
  app.provide(themeStorageKey, createLocalThemeStorage(window.localStorage))
  app.provide(editorShareStorageKey, createLocalEditorShareStorage(window.localStorage))
  app.provide(folderCopyServiceKey, createWailsFolderCopyService(folderCopyBindings, Events))
  app.provide(forwardServiceKey, createWailsForwardService(forwardBindings, Events))
  app.provide(terminalClipboardKey, createWailsTerminalClipboard(Clipboard))
  app.provide(fontSizeStorageKey, createLocalFontSizeStorage(window.localStorage))
  app.provide(
    terminalPreferencesStorageKey,
    createLocalTerminalPreferencesStorage(window.localStorage),
  )
  app.provide(lastTabsStorageKey, createLocalLastTabsStorage(window.localStorage))
  app.provide(shortcutStorageKey, createLocalShortcutStorage(window.localStorage))
  app.provide(chatWidthStorageKey, createLocalChatWidthStorage(window.localStorage))
  app.provide(chatEngineStorageKey, createLocalChatEngineStorage(window.localStorage))
  app.provide(dockerWidthStorageKey, createLocalDockerWidthStorage(window.localStorage))
  app.provide(systemdWidthStorageKey, createLocalSystemdWidthStorage(window.localStorage))
  app.provide(openingStorageKey, createLocalOpeningStorage(window.localStorage))
  app.provide(windowOpeningKey, createWindowOpening(document))
  app.provide(windowFrameKey, createWailsWindowFrame(Window, Events))
  app.provide(linkOpenerKey, createWailsLinkOpener(Browser))
  app.provide(chatServiceKey, createWailsChatService(chatBindings, Events))
  app.provide(
    attachmentServiceKey,
    createWailsAttachmentService(attachmentBindings, Events, navigator.clipboard),
  )
  app.provide(chatAgentsServiceKey, createWailsChatAgentsService(chatAgentsBindings, Events))
  app.provide(agentPlacesStorageKey, createLocalAgentPlacesStorage(window.localStorage))
  app.provide(chatOutcomeServiceKey, createWailsChatOutcomeService(chatOutcomeBindings, Events))
  app.provide(agentsBarStorageKey, createLocalAgentsBarStorage(window.localStorage))
  app.provide(windowCloseServiceKey, createWailsWindowCloseService(windowCloseBindings, Events))
  app.provide(agentAccessServiceKey, createWailsAgentAccessService(agentBridgeBindings))
  app.provide(agentChangesServiceKey, createWailsAgentChangesService(agentChangesBindings, Events))
  app.provide(agentClientsServiceKey, createWailsAgentClientsService(agentClientsBindings, Events))
  app.provide(agentTabServiceKey, createWailsAgentTabService(Events))
  app.provide(approvalServiceKey, createWailsApprovalService(approvalBindings, Events))
  app.provide(commandHistoryServiceKey, createWailsCommandHistoryService(commandHistoryBindings))
  app.provide(
    commandStatusServiceKey,
    createWailsCommandStatusService(commandStatusBindings, Events),
  )
  app.provide(takeoverServiceKey, createWailsTakeoverService(controlBindings, Events))
  app.provide(serverPortsServiceKey, createWailsServerPortsService(serverPortsBindings, Events))
  app.provide(shareServiceKey, createWailsShareService(shareBindings))
  app.provide(
    shellIntegrationServiceKey,
    createWailsShellIntegrationService(shellIntegrationBindings),
  )
  app.provide(glassLookStorageKey, createLocalGlassLookStorage(window.localStorage))
  app.provide(createGlassPainterKey, createWebglGlassPainter)
  app.provide(monitoringServiceKey, createWailsMonitoringService(monitoringBindings))
  app.provide(serverAlertServiceKey, createWailsServerAlertService(serverAlertBindings, Events))
  app.provide(panicServiceKey, createWailsPanicService(panicBindings, Events))
  app.provide(agentsMdServiceKey, createWailsAgentsMdService(agentsMdBindings))
  app.provide(policyServiceKey, createWailsPolicyService(policyBindings))
  app.provide(claudeCodeServiceKey, createWailsClaudeCodeService(claudeCodeBindings, window))
  app.provide(reconnectServiceKey, createWailsReconnectService(reconnectBindings, Events))
  app.provide(networkStatusKey, createBrowserNetworkStatus(window))
  app.provide(autoReconnectStorageKey, createLocalAutoReconnectStorage(window.localStorage))
  app.provide(
    hostIconServiceKey,
    createWailsHostIconService(hostIconBindings, Events, drawIconImage),
  )
  app.provide(hostKeyServiceKey, createWailsHostKeyService(hostKeyBindings, Events))
  app.provide(hostTrialServiceKey, createWailsHostTrialService(hostTrialBindings))
  app.provide(keyAuthServiceKey, createWailsKeyAuthService(keyAuthBindings))
  app.provide(sshKeyServiceKey, createWailsSshKeyService(sshKeyBindings))
  app.provide(userAgentServiceKey, createWailsUserAgentService(userAgentBindings, Events))
  app.provide(sudoServiceKey, createWailsSudoService(sudoBindings, Events))
  app.provide(auditServiceKey, createWailsAuditService(auditBindings))
  app.provide(trayServiceKey, createWailsTrayService(trayBindings, Events))
  app.provide(updateServiceKey, createWailsUpdateService(updateBindings, Events))
  app.provide(
    credentialServiceKey,
    createWailsCredentialService(vaultBindings, terminalBindings, Events),
  )
}
