import type {
  HostImport,
  ImportableHost,
  ImportableHosts,
} from '../../../types/hostimport/importableHost'
import type { HostImportService } from '../hostImportService'

/** Offers `hosts` and keeps what was saved. Set `error` to make every call reject with it. */
export class FakeHostImportService implements HostImportService {
  error: Error | null = null
  readonly saved: HostImport[] = []

  constructor(public hosts: ImportableHost[] = []) {}

  async read(): Promise<ImportableHosts> {
    if (this.error) throw this.error
    return { path: '/home/ana/.ssh/config', hosts: this.hosts }
  }

  async save(picked: HostImport[]): Promise<void> {
    if (this.error) throw this.error
    this.saved.push(...picked)
  }
}
