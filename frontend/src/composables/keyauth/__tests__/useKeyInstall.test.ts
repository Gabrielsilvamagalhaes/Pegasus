import { expect, test } from 'vitest'
import { effectScope } from 'vue'
import {
  FakeSshKeyService,
  keyFailure,
} from '../../../services/keyauth/__tests__/FakeSshKeyService'
import type { HostCandidate } from '../../../types/hosttrial/hostTrial'
import { passwordAuthentication } from '../../../types/keyauth/authentication'
import { useKeyInstall } from '../useKeyInstall'

const candidate: HostCandidate = {
  id: 'h1',
  address: '203.0.113.7',
  port: 22,
  user: 'deploy',
  authentication: passwordAuthentication,
  password: '',
}

function installOf(service: FakeSshKeyService, host: () => HostCandidate = () => candidate) {
  const scope = effectScope()
  const install = scope.run(() => useKeyInstall(service, '~/.ssh/id', host))
  if (!install) throw new Error('expected an active scope')
  return { ...install, leave: () => scope.stop() }
}

test('asks for the password only when the host has no login', async () => {
  const service = new FakeSshKeyService()
  service.refusals = [keyFailure('install_password'), keyFailure('install_login')]
  const { state, failure, start } = installOf(service)
  await start()
  expect([state.value, failure.value]).toEqual(['asking', null])
  await start('wrong')
  expect([state.value, failure.value?.code]).toEqual(['asking', 'keyauth.install_login'])
  await start('right')
  expect(state.value).toBe('done')
  expect(service.installs.map((install) => install.candidate.password)).toEqual([
    '',
    'wrong',
    'right',
  ])
})

test.each([
  ['install_refused', 'refused'],
  ['install_failed', 'failed'],
  ['agent_unsigned', 'failed'],
])('after %s it is %s', async (code, reached) => {
  const service = new FakeSshKeyService()
  service.refusals = [keyFailure(code)]
  const { state, failure, start } = installOf(service)
  await start()
  expect([state.value, failure.value?.code]).toEqual([reached, `keyauth.${code}`])
})

test('says what is wrong with the form of the host', async () => {
  const { state, failure, start } = installOf(new FakeSshKeyService(), () => {
    throw new Error('port', { cause: { code: 'hosts.invalid_port', detail: 'port' } })
  })
  await start()
  expect([state.value, failure.value?.code]).toEqual(['failed', 'hosts.invalid_port'])
})

test('stops when the dialog is left', async () => {
  const service = new FakeSshKeyService()
  const { start, leave } = installOf(service)
  await start()
  expect(service.installs[0]?.signal.aborted).toBe(false)
  leave()
  expect(service.installs[0]?.signal.aborted).toBe(true)
})
