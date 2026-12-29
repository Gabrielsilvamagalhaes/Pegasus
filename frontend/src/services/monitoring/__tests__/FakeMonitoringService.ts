import type { ServerReading, ServerRegion } from '../../../types/monitoring/monitoring'
import type { TerminalSessionId } from '../../../types/terminal/terminal'
import type { MonitoringService } from '../monitoringService'

const gigabyte = 1024 ** 3

/** A reading of a server with 4 of 16 GB in use, overridable part by part. */
export function serverReading(over: Partial<ServerReading> = {}): ServerReading {
  return {
    system: { name: 'Ubuntu 24.04', kernel: '6.8.0', architecture: 'x86_64', uptime: 200_000 },
    cpu: { model: 'EPYC', cores: 4, busy: 100, total: 1000, load: ['0.10', '0.20', '0.30'] },
    memory: { total: 16 * gigabyte, available: 12 * gigabyte, swapTotal: 0, swapFree: 0 },
    filesystems: [
      {
        mountedOn: '/',
        device: '/dev/sda1',
        type: 'ext4',
        size: 100 * gigabyte,
        used: 40 * gigabyte,
        free: 60 * gigabyte,
      },
    ],
    storageFailure: '',
    ...over,
  }
}

/** A server that a provider told nothing about, overridable part by part. */
export function serverRegion(over: Partial<ServerRegion> = {}): ServerRegion {
  return { city: '', country: '', provider: '', code: '', isEstimate: false, ...over }
}

/** An error of the backend, such as "not_linux". */
export function monitoringError(kind: string, params: Record<string, string> = {}): Error {
  return new Error(kind, { cause: { code: `monitoring.${kind}`, detail: kind, params } })
}

/**
 * A server in memory, whose CPU is half busy between any two readings. Set `error` to
 * make every reading reject with it. `hold` keeps readings from settling until its result
 * is called.
 */
export class FakeMonitoringService implements MonitoringService {
  error: Error | null = null
  answer: ServerReading = serverReading()
  region: ServerRegion = serverRegion()
  /** The sessions whose region was asked, in order. */
  readonly askedRegions: TerminalSessionId[] = []
  /** The sessions that were asked, in order. */
  readonly asked: TerminalSessionId[] = []
  private held: Promise<void> = Promise.resolve()

  hold(): () => void {
    let release = () => {}
    this.held = new Promise((resolve) => {
      release = resolve
    })
    return () => release()
  }

  async readServer(id: TerminalSessionId): Promise<ServerReading> {
    this.asked.push(id)
    await this.held
    if (this.error) throw this.error
    const { cpu } = this.answer
    this.answer = {
      ...this.answer,
      cpu: { ...cpu, busy: cpu.busy + 50, total: cpu.total + 100 },
    }
    return this.answer
  }

  async readRegion(id: TerminalSessionId): Promise<ServerRegion> {
    this.askedRegions.push(id)
    if (this.error) throw this.error
    return this.region
  }
}
