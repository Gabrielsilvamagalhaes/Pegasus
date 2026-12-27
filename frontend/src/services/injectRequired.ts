import { type InjectionKey, inject } from 'vue'

/**
 * Injects a service and fails loudly when nothing provided it. Call it from
 * `<script setup>`.
 *
 * @example const service = injectRequired(terminalServiceKey)
 */
export function injectRequired<Service>(key: InjectionKey<Service>): Service {
  const service = inject(key)
  if (service === undefined) {
    throw new Error(`missing service: ${String(key)}; expected a line in provideServices.ts`)
  }
  return service
}
