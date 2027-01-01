import type { SystemdChange, SystemdOutcome, SystemdOverview } from '../../types/systemd/systemd'
import type { TerminalSize } from '../../types/terminal/terminal'
import type { Bound } from '../bound'
import type { SystemdService } from './systemdService'

/** The functions of SystemdService in internal/app. */
export interface SystemdBindings {
  SystemdOverview(id: string): PromiseLike<Bound<SystemdOverview>>
  ChangeSystemdService(id: string, change: Bound<SystemdChange>): PromiseLike<SystemdOutcome>
  FollowSystemdLogs(id: string, unit: string, name: string, size: TerminalSize): PromiseLike<string>
}

/**
 * Creates the SystemdService that talks to the Go backend.
 *
 * @example createWailsSystemdService(systemdBindings)
 */
export function createWailsSystemdService(bindings: SystemdBindings): SystemdService {
  return {
    overview: async (id) => {
      const { services, ...about } = await bindings.SystemdOverview(id)
      // Go sends null for a list without items.
      const units = (services ?? []).map((unit) => ({ ...unit, lastLines: unit.lastLines ?? [] }))
      return { ...about, services: units } as SystemdOverview
    },
    change: async (id, change) => bindings.ChangeSystemdService(id, change),
    followLogs: async (id, unit, name, size) => bindings.FollowSystemdLogs(id, unit, name, size),
  }
}
