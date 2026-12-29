import type { InjectionKey } from 'vue'
import type { HostImport, ImportableHosts } from '../../types/hostimport/importableHost'

/**
 * The hosts of the SSH config of the user. Every call rejects with an error that
 * `readCallFailure` understands.
 */
export interface HostImportService {
  /** Reads the file and saves nothing. */
  read(): Promise<ImportableHosts>
  /** Saves all of them, or none. */
  save(picked: HostImport[]): Promise<void>
}

/**
 * Injects the host import service.
 *
 * @example const service = injectRequired(hostImportServiceKey)
 */
export const hostImportServiceKey: InjectionKey<HostImportService> = Symbol('HostImportService')
