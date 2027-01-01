import { expect, test } from 'vitest'
import {
  FakeSystemdService,
  systemdError,
  systemdUnit,
} from '../../../services/systemd/__tests__/FakeSystemdService'
import { useServiceActions } from '../useServiceActions'

function setUp() {
  const service = new FakeSystemdService()
  const reads: string[] = []
  const logs: string[] = []
  const actions = useServiceActions(service, {
    sessionId: () => 's-web',
    refresh: async () => void reads.push('read'),
    openLogs: async ({ unit }) => void logs.push(await service.followLogs('s-web', unit)),
  })
  return { service, actions, reads, logs }
}

const nginx = systemdUnit('nginx')

test('a restart runs at once, and one of the way to the server asks first', async () => {
  const { service, actions, reads } = setUp()
  await actions.ask('restart', nginx)
  expect(service.changes).toHaveLength(1)
  expect(reads).toEqual(['read'])
  await actions.ask('restart', systemdUnit('ssh', { risk: 'ssh' }))
  expect(service.changes).toHaveLength(1)
  expect(actions.question.value).toEqual({
    ...{ unit: 'ssh.service', action: 'restart', about: 'action' },
  })
})

test('asking the same again takes the question away', async () => {
  const { service, actions } = setUp()
  await actions.ask('stop', nginx)
  await actions.ask('stop', nginx)
  expect(actions.question.value).toBeNull()
  expect(service.changes).toEqual([])
})

test('asks for the password until sudo takes it', async () => {
  const { service, actions, reads } = setUp()
  service.password = 'right'
  await actions.ask('restart', nginx)
  expect(actions.question.value?.about).toBe('password')
  await actions.answer({ password: 'typo', keep: false })
  expect(actions.question.value?.about).toBe('wrong')
  expect(reads).toEqual([])
  await actions.answer({ password: 'right', keep: true })
  expect(actions.question.value).toBeNull()
  expect(service.changes.at(-1)).toMatchObject({ password: 'right', keepPassword: true })
})

test('one service does one thing at a time', async () => {
  const { service, actions } = setUp()
  const release = service.hold()
  const first = actions.ask('restart', nginx)
  await actions.ask('reload', nginx)
  expect(actions.working.get('nginx.service')).toBe('restart')
  release()
  await first
  expect(service.changes).toHaveLength(1)
  expect(actions.working.size).toBe(0)
})

test('remembers a start that failed until the user looks again', async () => {
  const { service, actions } = setUp()
  service.outcome = { aftermath: { hasFailed: true, seconds: 2 }, keepFailure: '' }
  await actions.ask('start', nginx)
  expect(actions.crashes.get('nginx.service')).toEqual({ action: 'start', seconds: 2 })
  actions.forgetCrashes()
  expect(actions.crashes.size).toBe(0)
})

test('says what went wrong, and that this user may not become root', async () => {
  const { service, actions } = setUp()
  service.changeError = systemdError('no_sudo')
  await actions.ask('restart', nginx)
  expect(actions.isDenied.value).toBe(true)
  expect(actions.failed.value).toMatchObject({ asked: 'restart', unit: 'nginx.service' })
  service.changeError = systemdError('session_ended')
  await actions.followLogs(nginx)
  expect(actions.failed.value).toMatchObject({
    ...{ asked: 'logs', failure: { code: 'systemd.session_ended' } },
  })
})

test('a password that could not be saved is told apart from the change', async () => {
  const { service, actions } = setUp()
  service.outcome = { ...service.outcome, keepFailure: 'vault.unavailable' }
  await actions.ask('restart', nginx)
  expect(actions.failed.value).toMatchObject({
    ...{ asked: 'keep', failure: { code: 'vault.unavailable' } },
  })
})
