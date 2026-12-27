import { expect, test } from 'vitest'
import {
  createWailsShellIntegrationService,
  type ShellIntegrationBindings,
} from '../wailsShellIntegrationService'

class FakeShellIntegrationBindings implements ShellIntegrationBindings {
  readonly switches: Record<string, boolean> = {}

  async ShellIntegration(id: string): Promise<boolean> {
    return this.switches[id] ?? true
  }

  async SetShellIntegration(id: string, isOn: boolean): Promise<void> {
    this.switches[id] = isOn
  }
}

test('reads and writes the switch of one host', async () => {
  const service = createWailsShellIntegrationService(new FakeShellIntegrationBindings())
  await service.setOn('a', false)
  expect(await service.isOn('a')).toBe(false)
  expect(await service.isOn('b')).toBe(true)
})
