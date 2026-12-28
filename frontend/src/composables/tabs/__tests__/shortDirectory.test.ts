import { expect, test } from 'vitest'
import { shortDirectory } from '../shortDirectory'

test.each([
  ['', ''],
  ['/', '/'],
  ['/srv', '/srv'],
  ['/srv/app', '/srv/app'],
  ['/srv/app/current', '…/app/current'],
  ['/var/www/a site/public', '…/a site/public'],
])('%s reads as %s', (path, shown) => {
  expect(shortDirectory(path)).toBe(shown)
})
