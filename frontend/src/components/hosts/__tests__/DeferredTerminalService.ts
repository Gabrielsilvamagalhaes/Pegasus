import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import type { PasswordLogin, TerminalSessionId } from '../../../types/terminal/terminal'

/** Leaves each connection pending until the test calls `succeed` or `fail`. */
export class DeferredTerminalService extends FakeTerminalService {
  private settle: ((error: Error | null) => void)[] = []

  override async openWithPassword(login: PasswordLogin): Promise<TerminalSessionId> {
    this.logins.push(login)
    return new Promise((resolve, reject) => {
      this.settle.push((error) => (error ? reject(error) : resolve(this.nextSessionId())))
    })
  }

  succeed(): void {
    this.settle.shift()?.(null)
  }

  fail(code: string): void {
    this.settle.shift()?.(new Error(code, { cause: { code, detail: code } }))
  }
}
