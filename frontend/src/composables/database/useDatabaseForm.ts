import { type Reactive, type Ref, reactive, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { DatabaseService } from '../../services/database/databaseService'
import { useDatabaseStore } from '../../stores/database/useDatabaseStore'
import type {
  DatabaseConnection,
  DatabaseDetails,
  DatabaseServer,
} from '../../types/database/connection'
import type { DatabaseLink } from '../../types/database/document'
import { useDatabaseLinks } from './useDatabaseLinks'

const defaultPort = 3306

/** The inputs of the form, as typed. The password is not here: it stays in its field. */
export interface DatabaseFields extends Omit<DatabaseDetails, 'engine' | 'port'> {
  port: string
  remembers: boolean
}

/** State and actions of the form of a connection. */
export interface DatabaseForm {
  fields: Reactive<DatabaseFields>
  isBusy: Ref<'' | 'saving' | 'testing' | 'deleting'>
  failure: ShallowRef<CallFailure | null>
  /** What answered the last test. */
  tested: ShallowRef<DatabaseServer | null>
  /** Forgets the last test, as something else was typed. */
  forgetTest(): void
  test(): Promise<void>
  /** Saves the connection and opens it. */
  submit(): Promise<void>
  remove(): Promise<void>
}

function fieldsOf(saved: DatabaseConnection | null): DatabaseFields {
  const reach = saved?.reach ?? 'server'
  return {
    name: saved?.name ?? '',
    reach,
    hostId: saved?.hostId ?? '',
    address: saved?.address ?? '127.0.0.1',
    port: String(saved?.port ?? defaultPort),
    encryption: reach === 'server' ? 'verified' : (saved?.encryption ?? 'verified'),
    certificate: saved?.certificate ?? '',
    user: saved?.user ?? '',
    database: saved?.database ?? '',
    readOnly: saved?.readOnly ?? true,
    agentAllowed: saved?.agentAllowed ?? false,
    agentReadsFreely: saved?.agentReadsFreely ?? false,
    remembers: saved ? saved.hasPassword : true,
  }
}

/** The backend checks the range; only it receives numbers, so digits are checked here. */
function parsePort(typed: string): number {
  const value = typed.trim()
  if (!value) return defaultPort
  if (/^\d{1,5}$/.test(value)) return Number(value)
  const detail = `invalid port: ${value}; expected 1-65535`
  throw new Error(detail, { cause: { code: 'database.invalid_port', detail, params: { value } } })
}

function detailsOf({ remembers: _, port, ...fields }: DatabaseFields): DatabaseDetails {
  return { ...fields, engine: 'mysql', port: parsePort(port) }
}

const isSamePlace = (one: DatabaseConnection, other: DatabaseConnection) =>
  (['reach', 'hostId', 'address', 'port'] as const).every((part) => one[part] === other[part])

/** What was open belongs to the server it came from. */
function forgetOtherPlace(
  link: DatabaseLink | undefined,
  before: DatabaseConnection | null,
  after: DatabaseConnection,
): void {
  if (!link || !before || isSamePlace(before, after)) return
  Object.assign(link, { documents: [], shownId: '', databases: [], expanded: [], lists: {} })
}

/** What the steps of the form share. */
interface FormSteps {
  service: DatabaseService
  saved: ShallowRef<DatabaseConnection | null>
  /** The typed password, or null for the saved one. */
  password(): string | null
  close(): void
}

type FormState = Pick<DatabaseForm, 'fields' | 'isBusy' | 'failure' | 'tested'>

/** Runs one step at a time, and shows why it failed. */
function stepRunner({ isBusy, failure, tested }: FormState) {
  return async (name: 'saving' | 'testing' | 'deleting', step: () => Promise<void>) => {
    if (isBusy.value) return
    isBusy.value = name
    failure.value = null
    tested.value = null
    try {
      await step()
    } catch (error) {
      failure.value = readCallFailure(error)
    } finally {
      isBusy.value = ''
    }
  }
}

function useSaving({ service, saved, password, close }: FormSteps, { fields }: FormState) {
  const store = useDatabaseStore()
  const links = useDatabaseLinks(service)
  return async () => {
    const typed = password()
    const before = saved.value
    const after = await service.save(before?.id ?? null, detailsOf(fields), fields.remembers)
    saved.value = after
    store.put(after)
    forgetOtherPlace(store.links[after.id], before, after)
    close()
    void links.connect(after.id, typed, fields.remembers)
  }
}

/**
 * State of the form of a connection. A retry changes the connection that was saved
 * instead of making a second one.
 *
 * @example const form = useDatabaseForm({ service, connection, password: () => null, close })
 */
export function useDatabaseForm(
  parts: Pick<FormSteps, 'service' | 'password' | 'close'> & {
    connection: DatabaseConnection | null
  },
): DatabaseForm {
  const { service, connection, password, close } = parts
  const saved = shallowRef(connection)
  const state: FormState = {
    fields: reactive(fieldsOf(connection)),
    isBusy: ref(''),
    failure: shallowRef<CallFailure | null>(null),
    tested: shallowRef<DatabaseServer | null>(null),
  }
  const store = useDatabaseStore()
  const links = useDatabaseLinks(service)
  const run = stepRunner(state)
  const save = useSaving({ service, saved, password, close }, state)
  return {
    ...state,
    forgetTest: () => {
      state.tested.value = null
    },
    test: () =>
      run('testing', async () => {
        const details = detailsOf(state.fields)
        state.tested.value = await service.test(saved.value?.id ?? null, details, password())
      }),
    submit: () => run('saving', save),
    remove: () =>
      run('deleting', async () => {
        const id = saved.value?.id
        if (!id) return
        await service.delete(id)
        if (store.links[id]) links.disconnect(id)
        store.forget(id)
        close()
      }),
  }
}
