import type { ShellIntegrationService } from './shellIntegrationService'

/** The functions Wails generates for ShellIntegrationService in internal/app. */
export interface ShellIntegrationBindings {
  ShellIntegration(id: string): PromiseLike<boolean>
  SetShellIntegration(id: string, isOn: boolean): PromiseLike<void>
}

/**
 * Creates the ShellIntegrationService that talks to the Go backend.
 *
 * @example createWailsShellIntegrationService(shellIntegrationBindings)
 */
export function createWailsShellIntegrationService(
  bindings: ShellIntegrationBindings,
): ShellIntegrationService {
  return {
    isOn: async (id) => bindings.ShellIntegration(id),
    setOn: async (id, isOn) => bindings.SetShellIntegration(id, isOn),
  }
}
