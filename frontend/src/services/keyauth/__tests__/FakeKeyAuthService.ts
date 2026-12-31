import type { HostId } from '../../../types/hosts/host'
import {
  type HostAuthentication,
  type KeyFacts,
  passwordAuthentication,
} from '../../../types/keyauth/authentication'
import type { KeyAuthService } from '../keyAuthService'

/** Keeps the methods in memory. Set `error` to make every call reject with it. */
export class FakeKeyAuthService implements KeyAuthService {
  error: Error | null = null
  /** What the user chooses in the dialog. */
  chosen = ''
  /** What each file is. A file that is not here is missing. */
  readonly files = new Map<string, KeyFacts | Error>()
  readonly saved: Map<HostId, HostAuthentication>
  readonly writes: ({ id: HostId } & HostAuthentication)[] = []

  constructor(saved: [HostId, HostAuthentication][] = []) {
    this.saved = new Map(saved)
  }

  async read(id: HostId): Promise<HostAuthentication> {
    if (this.error) throw this.error
    return this.saved.get(id) ?? passwordAuthentication
  }

  async save(id: HostId, authentication: HostAuthentication): Promise<void> {
    if (this.error) throw this.error
    this.writes.push({ id, ...authentication })
    this.saved.set(id, authentication)
  }

  async chooseFile(): Promise<string> {
    if (this.error) throw this.error
    return this.chosen
  }

  async checkFile(path: string): Promise<KeyFacts> {
    const found = this.files.get(path)
    if (found && !(found instanceof Error)) return found
    const cause = { code: 'keyauth.missing', detail: 'no such file', params: { path } }
    throw found ?? new Error('no such file', { cause })
  }
}
