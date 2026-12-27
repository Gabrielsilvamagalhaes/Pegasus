import { type Reactive, reactive, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { Forward, ForwardDetails, ForwardId } from '../../types/forward/forward'

/** The inputs of a forward, as typed. */
export interface ForwardFields {
  label: string
  localPort: string
  remoteHost: string
  remotePort: string
}

/** The form that adds a forward or changes one. */
export interface ForwardForm {
  fields: Reactive<ForwardFields>
  /** The forward being changed, null while adding one. */
  editing: ShallowRef<ForwardId | null>
  failure: ShallowRef<CallFailure | null>
  edit(forward: Forward): void
  reset(): void
  submit(): Promise<void>
}

type SaveForward = (id: ForwardId | null, details: ForwardDetails) => Promise<void>

const emptyFields: ForwardFields = {
  label: '',
  localPort: '',
  remoteHost: '127.0.0.1',
  remotePort: '',
}

function invalid(field: string, value: string, expected: string): never {
  const detail = `invalid ${field}: ${value}; expected ${expected}`
  const code = `forward.invalid_${field}`
  throw new Error(detail, { cause: { code, detail, params: { value } } })
}

function parsePort(field: string, typed: string): number {
  const value = typed.trim()
  const port = /^\d{1,5}$/.test(value) ? Number(value) : 0
  if (port < 1 || port > 65535) invalid(field, value, '1-65535')
  return port
}

function requireText(field: string, typed: string): string {
  const value = typed.trim()
  if (!value) invalid(field, value, 'a value')
  return value
}

function detailsOf(fields: ForwardFields): ForwardDetails {
  return {
    label: requireText('label', fields.label),
    localPort: parsePort('local_port', fields.localPort),
    remoteHost: requireText('remote_host', fields.remoteHost),
    remotePort: parsePort('remote_port', fields.remotePort),
  }
}

function fieldsOf(forward: Forward): ForwardFields {
  const { label, localPort, remoteHost, remotePort } = forward
  return { label, localPort: String(localPort), remoteHost, remotePort: String(remotePort) }
}

/** Puts another forward, or none, in the form. */
function shower(form: Pick<ForwardForm, 'fields' | 'editing' | 'failure'>) {
  return (id: ForwardId | null, next: ForwardFields): void => {
    form.editing.value = id
    form.failure.value = null
    Object.assign(form.fields, next)
  }
}

/**
 * State of the forward form. `save` creates when the ID is null. A failure
 * keeps what was typed.
 *
 * @example const form = useForwardForm((id, details) => forwards.save(id, details))
 */
export function useForwardForm(save: SaveForward): ForwardForm {
  const fields = reactive({ ...emptyFields })
  const editing = shallowRef<ForwardId | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  const show = shower({ fields, editing, failure })
  async function submit(): Promise<void> {
    try {
      await save(editing.value, detailsOf(fields))
      show(null, emptyFields)
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }
  const edit = (forward: Forward): void => show(forward.id, fieldsOf(forward))
  return { fields, editing, failure, edit, reset: () => show(null, emptyFields), submit }
}
