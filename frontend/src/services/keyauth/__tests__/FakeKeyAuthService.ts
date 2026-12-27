import type { HostId } from '../../../types/hosts/host'
import type { HostAuthentication } from '../../../types/keyauth/authentication'
import type { KeyAuthService } from '../keyAuthService'

/** Keeps the methods in memory. Set `error` to make every call reject with it. */
export class FakeKeyAuthService implements KeyAuthService {
  error: Error | null = null
  readonly saved: Map<HostId, HostAuthentication>
  readonly writes: ({ id: HostId } & HostAuthentication)[] = []

  constructor(saved: [HostId, HostAuthentication][] = []) {
    this.saved = new Map(saved)
  }

  async read(id: HostId): Promise<HostAuthentication> {
    if (this.error) throw this.error
    return this.saved.get(id) ?? { method: 'password', keyPath: '' }
  }

  async save(id: HostId, authentication: HostAuthentication): Promise<void> {
    if (this.error) throw this.error
    this.writes.push({ id, ...authentication })
    this.saved.set(id, authentication)
  }
}
