import type { HostCandidate } from '../../../types/hosttrial/hostTrial'
import type { KeyWish, MadeKey } from '../../../types/keyauth/sshKey'
import type { SshKeyService } from '../sshKeyService'

/** An error with a code of the backend. */
export function keyFailure(code: string, params: Record<string, string> = {}): Error {
  return new Error(code, { cause: { code: `keyauth.${code}`, detail: code, params } })
}

/** Makes keys without files. `refusals` are what the next installs reject with, in order. */
export class FakeSshKeyService implements SshKeyService {
  error: Error | null = null
  refusals: Error[] = []
  /** What the next install waits for. */
  answer: Promise<void> = Promise.resolve()
  readonly wishes: KeyWish[] = []
  readonly installs: { path: string; candidate: HostCandidate; signal: AbortSignal }[] = []

  async defaultComment(): Promise<string> {
    return 'ana@laptop'
  }

  async generate(wish: KeyWish): Promise<MadeKey> {
    if (this.error) throw this.error
    this.wishes.push(wish)
    const algorithm = wish.kind === 'rsa' ? 'ssh-rsa' : 'ssh-ed25519'
    const line = `${algorithm} AAAA ${wish.comment}`
    return { path: `~/.ssh/${wish.name}`, line, fingerprint: 'SHA256:made', algorithm }
  }

  async putOnHost(path: string, candidate: HostCandidate, signal: AbortSignal): Promise<void> {
    this.installs.push({ path, candidate, signal })
    await this.answer
    const refusal = this.refusals.shift()
    if (refusal) throw refusal
  }
}
