import {
  type InjectionKey,
  inject,
  type Reactive,
  type Ref,
  reactive,
  ref,
  type ShallowRef,
  shallowRef,
} from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { Host, HostDetails, HostId } from '../../types/hosts/host'
import type { HostCandidate, HostLogin } from '../../types/hosttrial/hostTrial'
import { passwordAuthentication } from '../../types/keyauth/authentication'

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

/**
 * Refuses a save by throwing an Error whose cause is a `CallFailure`, as
 * `readCallFailure` reads it.
 */
export type HostSaveCheck = () => void

/**
 * What a section knows of how to log in, as typed. It may refuse as a
 * `HostSaveCheck` does.
 */
export type HostLoginPart = () => Partial<HostLogin>

/** What a section of the host form can do. */
export interface HostFormSectionContext {
  onSaved(hook: HostSavedHook): void
  /**
   * Checks the section's own fields before the host is saved. Use it for what
   * must not leave a host half configured, such as a key path, a host policy or
   * a sudo password: `onSaved` runs when the host already exists.
   *
   * @example useHostFormSection().beforeSave(() => assertKeyPath(keyPath.value))
   */
  beforeSave(check: HostSaveCheck): void
  /**
   * Says what the section knows of the login, when the user tests the connection.
   *
   * @example useHostFormSection().describeLogin(() => ({ password: input.value?.value ?? '' }))
   */
  describeLogin(part: HostLoginPart): void
  /**
   * Says that the section changed a value that nobody typed, such as a chosen file:
   * the form hears of typing by itself.
   *
   * @example useHostFormSection().noteChange()
   */
  noteChange(): void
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

/** The host the form is about, as it is typed right now. */
export interface HostFormSubject {
  /** What to call the host. Empty for a new one without a name or address. */
  name(): string
  /** `HostForm.candidate`. */
  candidate(): HostCandidate
}

/**
 * Injects the host of the form, for a section that connects to it.
 *
 * @example const subject = injectRequired(hostFormSubjectKey)
 */
export const hostFormSubjectKey: InjectionKey<HostFormSubject> = Symbol('HostFormSubject')

function fieldsOf(host: Partial<HostDetails> | null): HostFields {
  return {
    name: host?.name ?? '',
    address: host?.address ?? '',
    port: String(host?.port ?? defaultPort),
    user: host?.user ?? '',
    tags: host?.tags?.join(', ') ?? '',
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

/** State and actions of the host form. */
export interface HostForm {
  fields: Reactive<HostFields>
  /** The host as last saved, null for a new one that was not saved yet. */
  saved: ShallowRef<Host | null>
  saving: Ref<boolean>
  failure: ShallowRef<CallFailure | null>
  section: HostFormSectionContext
  /** Resolves to whether everything was saved. */
  submit(): Promise<boolean>
  /** The host as typed, to test it. Throws what `readCallFailure` reads. */
  candidate(): HostCandidate
}

type SaveHost = (id: HostId | null, details: HostDetails) => Promise<Host>

/** What the sections registered. */
interface SectionHooks {
  checks: HostSaveCheck[]
  saved: HostSavedHook[]
  login: HostLoginPart[]
}

/** Holds the typed password, so the caller sends it and forgets it. */
function candidateOf(
  { fields, saved }: Pick<HostForm, 'fields' | 'saved'>,
  login: readonly HostLoginPart[],
): HostCandidate {
  const candidate: HostCandidate = {
    id: saved.value?.id ?? null,
    address: fields.address,
    port: parsePort(fields.port),
    user: fields.user,
    authentication: passwordAuthentication,
    password: '',
  }
  return Object.assign(candidate, ...login.map((part) => part()))
}

/** Saves the host if no section refuses, then lets each save what belongs to it. */
async function saveWithSections(
  form: Pick<HostForm, 'fields' | 'saved'>,
  save: SaveHost,
  hooks: SectionHooks,
): Promise<void> {
  for (const check of hooks.checks) check()
  const host = await save(form.saved.value?.id ?? null, detailsOf(form.fields))
  form.saved.value = host
  for (const hook of hooks.saved) await hook(host)
}

async function submitForm(
  form: Pick<HostForm, 'fields' | 'saved' | 'saving' | 'failure'>,
  save: SaveHost,
  hooks: SectionHooks,
): Promise<boolean> {
  form.saving.value = true
  form.failure.value = null
  try {
    await saveWithSections(form, save, hooks)
    return true
  } catch (error) {
    form.failure.value = readCallFailure(error)
    return false
  } finally {
    form.saving.value = false
  }
}

/**
 * State of the host form. `save` creates when the ID is null. Once saved, a
 * retry updates that host instead of creating a second one. `draft` is what is
 * already known of a new host. `noteChange` hears of a value a section changed by itself.
 *
 * @example const form = useHostForm(host, (id, details) => store.save(service, id, details))
 */
export function useHostForm(
  initial: Host | null,
  save: SaveHost,
  draft: Partial<HostDetails> | null = null,
  noteChange: () => void = () => {},
): HostForm {
  const fields = reactive(fieldsOf(initial ?? draft))
  const saved = shallowRef(initial)
  const saving = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  const hooks: SectionHooks = { checks: [], saved: [], login: [] }
  const section: HostFormSectionContext = {
    onSaved: (hook) => hooks.saved.push(hook),
    beforeSave: (check) => hooks.checks.push(check),
    describeLogin: (part) => hooks.login.push(part),
    noteChange,
  }

  const state = { fields, saved, saving, failure }
  return {
    ...state,
    section,
    submit: () => submitForm(state, save, hooks),
    candidate: () => candidateOf(state, hooks.login),
  }
}
