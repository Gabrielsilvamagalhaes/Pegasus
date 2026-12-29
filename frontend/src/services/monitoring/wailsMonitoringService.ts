import type {
  CpuReading,
  Filesystem,
  ServerReading,
  ServerRegion,
} from '../../types/monitoring/monitoring'
import type { MonitoringService } from './monitoringService'

/** A reading as Go sends it: a list without items may be null. */
export type SentReading = Omit<ServerReading, 'cpu' | 'filesystems'> & {
  cpu: Omit<CpuReading, 'load'> & { load: string[] | null }
  filesystems: Filesystem[] | null
}

/** The functions of MonitoringService in internal/app. */
export interface MonitoringBindings {
  ReadServer(id: string): PromiseLike<SentReading>
  ReadRegion(id: string): PromiseLike<ServerRegion>
}

/**
 * Creates the MonitoringService that talks to the Go backend.
 *
 * @example createWailsMonitoringService(monitoringBindings)
 */
export function createWailsMonitoringService(bindings: MonitoringBindings): MonitoringService {
  return {
    readServer: async (id) => {
      const sent = await bindings.ReadServer(id)
      return {
        ...sent,
        cpu: { ...sent.cpu, load: sent.cpu.load ?? [] },
        filesystems: sent.filesystems ?? [],
      }
    },
    readRegion: async (id) => bindings.ReadRegion(id),
  }
}
