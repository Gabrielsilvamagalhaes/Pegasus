import type { ImportableHost } from '../../../types/hostimport/importableHost'

/** One host without obstacles, and one of each kind that has some. */
export function importableHosts(): ImportableHost[] {
  const free = (name: string): ImportableHost => ({
    name,
    address: `${name}.example.com`,
    port: 22,
    user: 'ana',
    tags: [],
    authentication: { method: 'password', keyPath: '' },
    savedAs: '',
    proxy: '',
    problem: null,
  })
  return [
    { ...free('web'), authentication: { method: 'key', keyPath: '~/.ssh/web' } },
    { ...free('inner'), proxy: 'bastion' },
    { ...free('db'), savedAs: 'db-1' },
    {
      ...free('broken'),
      port: 0,
      problem: { code: 'hosts.invalid_port', detail: '', params: { value: '0' } },
    },
  ]
}
