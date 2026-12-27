import { type InjectionKey, inject, reactive, ref, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { Host, HostDetails, HostId } from '../../types/hosts/host'

const defaultPort = 22

/** The form's inputs, as typed. */
export interface HostFields {
  name: string
  address: string
  port: string
  user: string
  /** Separated by commas. */
  tags: string
}

/** Runs after the host is saved. A rejection keeps the form open and is shown. */
export type HostSavedHook = (host: Host) => Promise<void>

/** What a section of the host form can do. */
export interface HostFormSectionContext {
  onSaved(hook: HostSavedHook): void
}

export const hostFormSectionKey: InjectionKey<HostFormSectionContext> = Symbol('HostFormSection')

/**
 * Lets a form section save its own data once the host has an ID.
 *
 * @example useHostFormSection().onSaved((host) => secrets.store(host.id, typed))
 */
export function useHostFormSection(): HostFormSectionContext {
  const context = inject(hostFormSectionKey)
  if (!context) throw new Error('missing host form; expected a section listed in hostFormSections')
  return context
}

function fieldsOf(host: Host | null): HostFields {
  return {
    name: host?.name ?? '',
    address: host?.address ?? '',
    port: String(host?.port ?? defaultPort),
    user: host?.user ?? '',
    tags: host?.tags.join(', ') ?? '',
  }
}

/** The backend checks the range; only it receives numbers, so digits are checked here. */
function parsePort(typed: string): number {
  const value = typed.trim()
  if (!value) return defaultPort
  if (/^\d{1,5}$/.test(value)) return Number(value)
  const detail = `invalid port: ${value}; expected 1-65535`
  throw new Error(detail, { cause: { code: 'hosts.invalid_port', detail, params: { value } } })
}

function detailsOf(fields: HostFields): HostDetails {
  const tags = fields.tags.split(',').map((tag) => tag.trim())
  return { ...fields, port: parsePort(fields.port), tags: tags.filter(Boolean) }
}

/**
 * State of the host form. `save` creates when the ID is null. Once saved, a
 * retry updates that host instead of creating a second one.
 *
 * @example const form = useHostForm(host, (id, details) => store.save(service, id, details))
 */
export function useHostForm(
  initial: Host | null,
  save: (id: HostId | null, details: HostDetails) => Promise<Host>,
) {
  const fields = reactive(fieldsOf(initial))
  const saved = shallowRef(initial)
  const saving = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  const hooks: HostSavedHook[] = []

  /** Resolves to whether everything was saved. */
  async function submit(): Promise<boolean> {
    saving.value = true
    failure.value = null
    try {
      const host = await save(saved.value?.id ?? null, detailsOf(fields))
      saved.value = host
      for (const hook of hooks) await hook(host)
      return true
    } catch (error) {
      failure.value = readCallFailure(error)
      return false
    } finally {
      saving.value = false
    }
  }

  const section: HostFormSectionContext = { onSaved: (hook) => hooks.push(hook) }

  return { fields, saved, saving, failure, section, submit }
}
