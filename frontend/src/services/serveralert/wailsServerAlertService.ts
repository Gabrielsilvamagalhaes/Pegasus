import type {
  AlertLimits,
  AlertMetric,
  ServerAlert,
  ServerLimits,
} from '../../types/serveralert/serverAlert'
import type { TerminalTarget } from '../../types/terminal/terminal'
import type { ServerAlertService } from './serverAlertService'

/** An alert as Go sends it: the generated type of a metric is an enum. */
export type SentAlert = Omit<ServerAlert, 'metric'> & { metric: string }

/** The functions of ServerAlertService in internal/app. */
export interface ServerAlertBindings {
  ListServerAlerts(): PromiseLike<SentAlert[] | null>
  ServerLimits(server: TerminalTarget): PromiseLike<ServerLimits>
  SaveSharedLimits(limits: AlertLimits): PromiseLike<void>
  SaveOwnLimits(server: TerminalTarget, limits: AlertLimits): PromiseLike<void>
  UseSharedLimits(server: TerminalTarget): PromiseLike<void>
  ServerAlertNotices(): PromiseLike<boolean>
  SetServerAlertNotices(isEnabled: boolean): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface ServerAlertEventSource {
  On(name: 'serveralert:changed', listener: () => void): () => void
  On(
    name: 'serveralert:raised',
    listener: (event: { data: { alerts: SentAlert[] | null } }) => void,
  ): () => void
}

function alertsOf(sent: SentAlert[] | null): ServerAlert[] {
  return (sent ?? []).map((alert) => ({ ...alert, metric: alert.metric as AlertMetric }))
}

/** Go refuses fields it does not know, and callers hand over more than a target. */
function targetOf({ user, address, port }: TerminalTarget): TerminalTarget {
  return { user, address, port }
}

function limitsOnly({ cpu, memory, storage }: AlertLimits): AlertLimits {
  return { cpu, memory, storage }
}

/**
 * Creates the ServerAlertService that talks to the Go backend.
 *
 * @example createWailsServerAlertService(serverAlertBindings, Events)
 */
export function createWailsServerAlertService(
  bindings: ServerAlertBindings,
  events: ServerAlertEventSource,
): ServerAlertService {
  return {
    list: async () => alertsOf(await bindings.ListServerAlerts()),
    limitsOf: async (server) => bindings.ServerLimits(targetOf(server)),
    saveShared: async (limits) => bindings.SaveSharedLimits(limitsOnly(limits)),
    saveOwn: async (server, limits) => bindings.SaveOwnLimits(targetOf(server), limitsOnly(limits)),
    useShared: async (server) => bindings.UseSharedLimits(targetOf(server)),
    readNotices: async () => bindings.ServerAlertNotices(),
    saveNotices: async (isEnabled) => bindings.SetServerAlertNotices(isEnabled),
    onChanged: (listener) => events.On('serveralert:changed', () => listener()),
    onRaised: (listener) =>
      events.On('serveralert:raised', ({ data }) => listener(alertsOf(data.alerts))),
  }
}
