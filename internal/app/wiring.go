package app

import (
	"context"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentsmd"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/commandhistory"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/querybook"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/serveralert"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/speechmodel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/systemtray"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/update"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// This file is the composition root. A feature adds one line per list below
// and keeps everything else in its own files (docs/adr/0001).

// dependencies holds what the services share.
type dependencies struct {
	terminalRelay *terminalRelay
	sessions      *session.Service
	hosts         *host.Repository
	registry      *session.Registry
	closeGuard    *WindowCloseGuard
	agentServer   *mcp.Server
	forwards      *ForwardService
	serverPorts   *ServerPortsService
	knownHosts    *ssh.KnownHostStore
	hostKeyPrompt *hostKeyPrompt
	hostSecrets   *vault.HostSecrets
	prompts       *credentialPrompts
	hostSessions  *session.HostSessions
	// dialer also tells whether a server answers, and reconnections opens what was lost.
	dialer          *ssh.Dialer
	reconnections   *session.HostReconnections
	databases       *DatabaseService
	agentDatabases  *agentDatabases
	databaseDialogs databaseDialogs
	queryBook       *QueryBookService
	hostTrials      *session.HostTrials
	keyMaker        *session.KeyMaker
	// userAgent is the ssh-agent of the user, and signing what it still has to sign.
	userAgent     *ssh.UserAgent
	signing       *signingNotice
	agentSessions *session.AgentSessions
	approvals     *approval.Queue
	// approvalTimeout and approvalNotices belong to approvals.
	approvalTimeout *approval.TimeoutSetting
	approvalNotices *approvalNotices
	notifier        *DesktopNotifier
	journal         *audit.Repository
	panicGate       *mcp.PanicGate
	sudo            *SudoService
	// agentsMD has the AGENTS.md of each host, and agentRules gives them to the agents.
	agentsMD        *agentsmd.Store
	agentsMDService *AgentsMDService
	agentRules      *mcp.RulesGate
	systemd         *SystemdService
	clientNews      mcp.ClientObserver
	updates         *UpdateService
	dictation       *DictationService
	chats           *chat.Team
	// chatAgents is who the agents of the chat are and whether there can be several.
	chatAgents *ChatAgentsService
	// attachments are the files of messages that are not sent yet.
	attachments    *attachment.Shelf
	fileAttachment *AttachmentService
	files          *FilesService
	keyDialog      keyFileDialog
	hostIcons      *HostIconService
	// lastConnections notes when the user connects to each host.
	lastConnections *LastConnectionService
	// usedCommands is what the user ran on each host.
	usedCommands *commandhistory.Repository
	// agentHistory is what agents changed in files, and agentChanges shows and undoes it.
	agentHistory *agentchange.History
	agentChanges *AgentChangesService
	// folderCopies are the folders that agents copy.
	folderCopies *transfer.FolderCopies
	// tray is where the window goes when it is closed, and panel is its icon there.
	tray  *TrayService
	panel *trayPanel
	panic *PanicService
	// serverAlerts watches what the connected servers use.
	serverAlerts *ServerAlertService
	// chatOutcomes tells that an agent of the chat finished.
	chatOutcomes *ChatOutcomeService
}

// composeDependencies builds the core objects, in dependency order. version is
// the one of this build, empty in a development build.
func composeDependencies(wails *application.App, raiser *mainWindowRaiser, version string) dependencies {
	deps := dependencies{notifier: NewDesktopNotifier(notifications.New()), keyDialog: wailsKeyFileDialog{wails}}
	composeFileDialogs(&deps, wails)
	deps.terminalRelay = newTerminalRelay(wailsTerminalEvents{emit: wails.Event.Emit})
	database := newDatabase()
	deps.hosts, deps.journal = host.NewRepository(database), audit.NewRepository(database)
	deps.knownHosts, deps.hostKeyPrompt = ssh.NewKnownHostStore(database), newHostKeyPrompt(wailsHostKeyEvents{emit: wails.Event.Emit})
	deps.dialer = newSSHDialer(ssh.NewTrustOnFirstUse(deps.knownHosts, deps.hostKeyPrompt).AlsoTrusting(userKnownHosts()))
	deps.registry = session.NewRegistry(deps.dialer, deps.terminalRelay)
	deps.sessions = deps.registry.Sessions()
	announceSessions(deps.registry, wails.Event.Emit)
	deps.hostIcons, deps.lastConnections = composeHostIcons(wails, deps.registry, deps.hosts), composeLastConnections(deps.registry, deps.hosts, wails.Event.Emit)
	deps.tray, deps.files = composeTray(&deps, database), composeWailsFiles(wails, deps.registry)
	deps.closeGuard = guardWindowClose(wails, deps.registry, deps.tray, raiser)
	composeCredentials(&deps, deps.dialer, database, wails.Event.Emit)
	composeAgentsMD(&deps, wailsFileManager{wails})
	composeDesktopTellers(&deps, database, wails)
	deps.forwards, deps.dictation = composeForwards(database, deps.registry, wails.Event.Emit), composeDictation(deps.hosts, database, executablePath(), wails.Event.Emit)
	deps.serverPorts, deps.updates = composeServerPorts(sessionServers{deps.registry, deps.hosts}, wails.Event.Emit), composeUpdates(deps, database, installedBuild(version), wails.Event.Emit)
	offerTrayPanel(&deps, wails)
	return deps
}

// composeDesktopTellers builds what tells of something on the desktop, or in the window
// while the user is in it.
func composeDesktopTellers(deps *dependencies, database *sqlitedb.Database, wails *application.App) {
	focus := followWindowFocus(wails)
	composeAgentBridge(deps, database, wails.Event.Emit, focus)
	// Here, as the bridge builds the saved sudo passwords.
	deps.files.withRoot(composeRootAccess(*deps))
	deps.closeGuard.followAgents(deps.chats)
	deps.serverAlerts = composeServerAlerts(deps, database, wails.Event.Emit, focus)
	deps.chatOutcomes = composeChatOutcomes(deps, database, wails.Event.Emit, focus)
}

// composeFileDialogs builds what asks the user for files of this computer alone.
func composeFileDialogs(deps *dependencies, wails *application.App) {
	dialogs := wailsFileDialogs{wails}
	deps.databaseDialogs = wailsDatabaseDialogs{dialogs}
	deps.attachments = &attachment.Shelf{}
	deps.fileAttachment = NewAttachmentService(deps.attachments, dialogs, wails.Clipboard, wails.Event.Emit)
}

// offerTrayPanel builds the panel of the tray and puts its icon there.
func offerTrayPanel(deps *dependencies, wails *application.App) {
	composeTrayPanel(deps, wails.Event.Emit)
	offerTrayIcon(wails, deps.panel)
}

// composeTrayPanel needs the sessions, the approvals, the panic gate and the chats.
func composeTrayPanel(deps *dependencies, emit func(string, ...any) bool) {
	deps.panic = NewPanicService(deps.panicGate, deps.registry).withAnswers(deps.chats.StopAll)
	panel := &trayPanel{
		sessions: deps.registry, requests: deps.approvals, agent: deps.panic, window: deps.closeGuard, emit: emit,
	}
	deps.panic.withNews(func() {
		emit(panicChanged)
		panel.noteChange()
	})
	deps.registry.OnOpened(func(session.Entry) { panel.noteChange() })
	deps.registry.OnEnded(panel.noteChange)
	deps.approvals.OnAsked(func(approval.Pending) { panel.noteChange() })
	deps.approvals.OnApproved(func(approval.Pending) { panel.noteChange() })
	deps.approvals.OnSettled(func(approval.ID) { panel.noteChange() })
	deps.panel = panel
}

// newDatabase returns the database of the user with the tables of every package.
func newDatabase() *sqlitedb.Database {
	return sqlitedb.New(sqlitedb.DefaultPath(),
		host.Migrations(), commandhistory.Migrations(),
		forward.Migrations(), chat.Migrations(), database.Migrations(), querybook.Migrations(),
		agentchange.Migrations(), ssh.Migrations(), audit.Migrations(), mcp.Migrations(), approval.Migrations(), update.Migrations(), systemtray.Migrations(), speechmodel.Migrations(), serveralert.Migrations(),
	)
}

// composeCredentials builds where the credentials of saved hosts come from:
// the keyring first, then a question to the user (issue #5). It needs the
// hosts and the registry.
func composeCredentials(
	deps *dependencies, dialer session.SSHDialer, database *sqlitedb.Database, emit func(string, ...any) bool,
) {
	deps.usedCommands = commandhistory.NewRepository(database)
	keyring := vault.NewKeyring()
	deps.hostSecrets = vault.NewHostSecrets(host.NewSecretRefs(database), keyring)
	composeAgentChanges(deps, database, keyring, emit)
	deps.prompts = newCredentialPrompts(emit)
	sources := composeKeySources(deps, emit)
	sourcesWith := hostSourcesOver(deps, sources)
	keys := sourcesWith(deps.prompts)
	deps.hostTrials = session.NewHostTrials(dialer, deps.hosts, sources, deps.hostSecrets)
	deps.hostSessions = session.NewHostSessions(deps.hosts, deps.registry, keys).WithShellIntegration(deps.hosts)
	deps.reconnections = session.NewHostReconnections(deps.hostSessions, sourcesWith, deps.dialer)
	composeDatabaseAccess(deps, database, session.NewHostTunnels(deps.hosts, dialer, keys), keyring, emit)
	deps.agentSessions = session.NewAgentSessions(deps.hosts, deps.hostSessions, deps.registry)
	deps.agentSessions.OnClosed(func(closed session.ClosedByAgent) { emit("session:closed-by-agent", closed) })
	announceControl(deps.agentSessions, emit)
	announceWaitingCommands(deps.agentSessions, deps.notifier, emit)
}

// composeDatabaseAccess builds what the user and the agents reach databases with.
func composeDatabaseAccess(
	deps *dependencies, database *sqlitedb.Database, tunnels *session.HostTunnels, keyring vault.SecretStore,
	emit func(string, ...any) bool,
) {
	history := querybook.NewHistory(database, time.Now)
	deps.queryBook = NewQueryBookService(querybook.NewSaved(database), history)
	deps.databases = composeDatabases(database, tunnels, keyring, deps.databaseDialogs, history, emit)
	deps.agentDatabases = newAgentDatabases(deps.databases, deps.hosts)
}

// hostSourcesOver builds the way a saved host authenticates, around whoever answers
// for what is not saved.
func hostSourcesOver(
	deps *dependencies, sources session.KeySources,
) func(session.CredentialPrompter) session.HostSources {
	return func(prompter session.CredentialPrompter) session.HostSources {
		passwords := session.NewHostPasswords(deps.hostSecrets, prompter)
		return session.NewHostKeys(deps.hosts, sources.Files, sources.Held, deps.hostSecrets, prompter, passwords)
	}
}

// composeKeySources builds where the keys of hosts come from (issue #34).
func composeKeySources(deps *dependencies, emit func(string, ...any) bool) session.KeySources {
	deps.signing = newSigningNotice(func(waiting bool) { emit(signingChanged, SigningChanged{Waiting: waiting}) })
	deps.userAgent = ssh.NewUserAgent(&net.Dialer{}, os.Getenv("SSH_AUTH_SOCK"), deps.signing)
	deps.keyMaker = session.NewKeyMaker(session.NewDiskKeyFolder(openSSHFolder()), deps.hostSecrets)
	return session.KeySources{Files: session.NewDiskKeyFiles(), Held: deps.userAgent, Made: deps.keyMaker}
}

// composeAgentBridge builds what stands between an agent and the sessions. The
// panic gate reads the block of the user before the server can answer anybody
// (issue #17).
func composeAgentBridge(
	deps *dependencies, database *sqlitedb.Database, emit func(string, ...any) bool, focus *windowFocus,
) {
	deps.approvals = newAnnouncedApprovals(emit)
	deps.approvals.FollowControl(deps.agentSessions)
	deps.approvals.KeepAnswers(approval.CommandKind, mcp.NewAllowlistAnswers(deps.registry, deps.hosts))
	deps.approvalTimeout = approval.NewTimeoutSetting(context.Background(), database, deps.approvals)
	deps.approvalNotices = newApprovalNotices(
		deps.approvals, deps.notifier, deps.registry, focus, approval.NewNoticeSetting(context.Background(), database),
	)
	deps.panicGate = mcp.NewPanicGate(context.Background(), mcp.NewAgentBlockStore(database), deps.approvals)
	deps.agentRules = mcp.NewRulesGate(deps.agentSessions, deps.agentsMD)
	deps.sudo = newSudoService(*deps, emit)
	deps.systemd = NewSystemdService(sessionServers{deps.registry, deps.hosts}, deps.sudo.passwords, deps.registry, deps.agentSessions)
	deps.clientNews = announceAgentClients(deps.agentSessions, emit)
	deps.agentServer = newAgentServer(*deps)
	composeChats(deps, database, emit)
}

// boundServices lists every service the frontend can call.
func boundServices(deps dependencies) []application.Service {
	return []application.Service{
		application.NewService(composeTerminalService(deps)), application.NewService(composeReconnectService(deps)), application.NewService(deps.closeGuard),
		application.NewService(NewHostService(hostsWithSecrets{deps.hosts, deps.hostSecrets}).withDeletionHooks(hostDeletionHooks(deps))),
		application.NewService(NewHostImportService(userSSHConfig(), deps.hosts)),
		application.NewService(composeBridgeService(deps)), application.NewService(deps.forwards), application.NewService(deps.files), application.NewService(deps.hostIcons), application.NewService(deps.lastConnections),
		application.NewService(NewClaudeCodeService(newClaudeCodeClient(), deps.agentServer)),
		application.NewService(NewHostKeyService(deps.hostKeyPrompt, deps.knownHosts)),
		application.NewService(NewVaultService(deps.hostSecrets, deps.prompts)),
		application.NewService(NewKeyAuthService(hostsWithNewKeys{deps.hosts, deps.keyMaker}, session.NewDiskKeyFiles(), deps.keyDialog)), application.NewService(NewHostTrialService(deps.hostTrials)),
		application.NewService(NewApprovalService(deps.approvals, deps.approvalTimeout, deps.approvalNotices)),
		application.NewService(NewControlService(deps.agentSessions)), application.NewService(composeAgentClients(deps)),
		application.NewService(NewShareService(deps.agentSessions)),
		application.NewService(NewCommandStatusService(deps.agentSessions)), application.NewService(NewShellIntegrationService(deps.hosts)),
		application.NewService(NewPolicyService(deps.hosts)), application.NewService(deps.agentsMDService), application.NewService(NewAuditService(deps.journal)), application.NewService(deps.agentChanges), application.NewService(NewFolderCopyService(deps.folderCopies)), application.NewService(NewCommandHistoryService(deps.usedCommands)), application.NewService(deps.databases), application.NewService(deps.queryBook),
		application.NewService(NewChatService(deps.chats, deps.hosts, deps.panicGate, newClaudeCodeClient(), deps.attachments)), application.NewService(deps.fileAttachment),
		application.NewService(deps.panic), application.NewService(deps.tray), application.NewService(deps.chatAgents), application.NewService(deps.chatOutcomes), application.NewService(deps.updates),
		application.NewService(deps.sudo), application.NewService(NewDockerService(sessionServers{deps.registry, deps.hosts}, deps.registry, deps.agentSessions)),
		application.NewService(NewMonitoringService(sessionServers{deps.registry, deps.hosts})), application.NewService(deps.serverAlerts), application.NewService(deps.dictation), application.NewService(NewWindowEdgeService(&gtkWindowStyler{})),
		application.NewService(composeSSHKeyService(deps)), application.NewService(deps.systemd), application.NewService(NewUserAgentService(deps.userAgent, deps.signing)), application.NewService(deps.serverPorts), application.NewService(deps.notifier),
	}
}

func composeTerminalService(deps dependencies) *TerminalService {
	return NewTerminalService(deps.sessions, deps.terminalRelay).withRegistry(deps.registry).
		withSavedHosts(deps.hostSessions).withPrivacy(deps.agentSessions)
}

func composeReconnectService(deps dependencies) *ReconnectService {
	return NewReconnectService(deps.reconnections, deps.registry, deps.agentSessions, deps.dialer, deps.forwards, deps.prompts)
}

func composeSSHKeyService(deps dependencies) *SSHKeyService {
	return NewSSHKeyService(deps.keyMaker, session.NewKeyInstalls(deps.hosts, deps.hostTrials))
}

func composeBridgeService(deps dependencies) *AgentBridgeService {
	server, access := journaledServer{deps.agentServer, deps.journal}, sharingAccess{deps.hosts, deps.agentSessions}
	return NewAgentBridgeService(server, access, agentsocket.DefaultPath())
}

func composeAgentClients(deps dependencies) *AgentClientsService {
	return NewAgentClientsService(deps.agentServer, deps.agentSessions)
}

// registerEvents declares every event the backend emits, which types them in
// the generated bindings. Wails panics on a repeated name, so it runs once.
func registerEvents() {
	application.RegisterEvent[TerminalOutput]("terminal:output")
	application.RegisterEvent[TerminalEnded]("terminal:ended")
	application.RegisterEvent[session.Entry]("session:opened")
	application.RegisterEvent[session.ClosedByAgent]("session:closed-by-agent")
	application.RegisterEvent[CloseRequested]("window:close-requested")
	application.RegisterEvent[forward.Status]("forward:changed")
	application.RegisterEvent[ApprovalAsked]("approval:asked")
	application.RegisterEvent[ApprovalSettled]("approval:settled")
	application.RegisterEvent[session.ControlState]("session:control-changed")
	application.RegisterEvent[session.CommandWaiting]("session:command-waiting")
	application.RegisterEvent[session.SudoPrompt]("sudo:prompt-changed")
	application.RegisterEvent[ServerAlertsRaised](serverAlertsRaised)
	application.RegisterEvent[FileCopyChanged](fileCopyChanged)
	application.RegisterEvent[chat.Change](chatChanged)
	application.RegisterEvent[string](chatFilesDropped)
	application.RegisterEvent[ChatOutcome](chatOutcomeTold)
	application.RegisterEvent[ChatWanted](chatWanted)
	registerLoginEvents()
	registerNews()
}

// registerLoginEvents declares what a connection may need of the user.
func registerLoginEvents() {
	application.RegisterEvent[HostKeyQuestion]("hostkey:asked")
	application.RegisterEvent[HostKeyQuestionSettled]("hostkey:settled")
	application.RegisterEvent[CredentialAsked]("credentials:asked")
	application.RegisterEvent[CredentialSettled]("credentials:settled")
	application.RegisterEvent[CredentialNotSaved]("credentials:not-saved")
	application.RegisterEvent[SigningChanged](signingChanged)
}

// registerNews declares the events that carry nothing: something is to be read again.
func registerNews() {
	application.RegisterEvent[DatabaseEnded](databaseEnded)
	application.RegisterEvent[application.Void](serverPortsChanged)
	application.RegisterEvent[application.Void]("agentclients:changed")
	application.RegisterEvent[application.Void](chatAgentsChanged)
	application.RegisterEvent[application.Void](updateChanged)
	registerDictationEvents()
	application.RegisterEvent[application.Void](agentChangesChanged)
	application.RegisterEvent[application.Void](folderCopiesChanged)
	application.RegisterEvent[application.Void](hostIconsChanged)
	application.RegisterEvent[application.Void](lastConnectionsChanged)
	application.RegisterEvent[application.Void](panicChanged)
	application.RegisterEvent[application.Void](serverAlertsChanged)
	application.RegisterEvent[application.Void](trayRequestsWanted)
	application.RegisterEvent[application.Void](trayAllowWanted)
}

// userKnownHosts holds the keys the user confirmed with ssh (issue #31).
func userKnownHosts() ssh.UserKnownHosts {
	return ssh.NewUserKnownHostsFile(filepath.Join(openSSHFolder(), "known_hosts"))
}

// openSSHFolder is where OpenSSH keeps the files of the user. Without a home
// folder it names one that is not there.
func openSSHFolder() string {
	home, err := os.UserHomeDir()
	if err != nil {
		slog.Warn("home_directory_unknown", "error", err.Error())
		return filepath.Join(string(filepath.Separator), "nonexistent", ".ssh")
	}
	return filepath.Join(home, ".ssh")
}

func newSSHDialer(verifier ssh.HostKeyVerifier) *ssh.Dialer {
	return ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, verifier)
}
