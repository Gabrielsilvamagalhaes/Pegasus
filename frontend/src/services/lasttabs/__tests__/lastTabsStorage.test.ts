import { expect, test } from 'vitest'
import type { LastTabs } from '../../../types/lasttabs/lastTab'
import { FakeWebStorage } from '../../opening/__tests__/FakeOpening'
import { createLocalLastTabsStorage } from '../lastTabsStorage'
import { readLastTabs } from '../readLastTabs'
import { splitsRenamed } from '../splitsRenamed'
import { noTabs } from './FakeLastTabsStorage'
import { lastTab } from './lastTabFixtures'

const pair = { way: 'row', share: 0.3, first: 'a', second: 'b' } as const

test('keeps the tabs, the choice and what the user was told', () => {
  const storage = createLocalLastTabsStorage(new FakeWebStorage())
  expect([storage.load(), storage.isOn(), storage.wasExplained()]).toEqual([noTabs, true, false])
  const tabs = [
    lastTab('a', { customName: 'Shop', directory: '/srv', isPrivate: true }),
    lastTab('b'),
  ]
  const kept: LastTabs = { tabs, splits: [pair], activeTabId: 'b' }
  storage.save(kept)
  storage.saveChoice(false)
  storage.noteExplained()
  expect([storage.load(), storage.isOn(), storage.wasExplained()]).toEqual([kept, false, true])
})

test.each([
  ['nothing', {}, noTabs],
  ['what is no list', { tabs: 'a', splits: 3 }, noTabs],
  ['a tab without a port', { tabs: [{ ...lastTab('a'), port: 0 }] }, noTabs],
  ['a tab without a user', { tabs: [{ ...lastTab('a'), user: 7 }] }, noTabs],
  ['a name that is there twice', { tabs: [lastTab('a'), lastTab('a')] }, { tabs: [lastTab('a')] }],
  [
    'a name that is too long',
    { tabs: [lastTab('a', { customName: ` ${'x'.repeat(70)}` })] },
    { tabs: [lastTab('a', { customName: 'x'.repeat(60) })] },
  ],
  [
    'a tab on screen that is gone',
    { tabs: [lastTab('a')], activeTabId: 'z' },
    { tabs: [lastTab('a')] },
  ],
])('reads around %s', (_, saved, expected) => {
  expect(readLastTabs(saved)).toEqual({ ...noTabs, ...expected })
})

test.each([
  ['with a tab that is gone', { ...pair, second: 'z' }],
  ['with a tab twice', { ...pair, second: 'a' }],
  ['with a part too small', { ...pair, share: 0.001 }],
  ['without a part', { way: 'row', share: 0.5, first: 'a' }],
  ['of an unknown way', { ...pair, way: 'pile' }],
  ['of one tab', 'a'],
])('leaves out a split %s', (_, split) => {
  const tabs = [lastTab('a'), lastTab('b')]
  expect(readLastTabs({ tabs, splits: [split] }).splits).toEqual([])
})

test('gives the splits the names of this run, in every part', () => {
  const nested = { way: 'column', share: 0.5, first: pair, second: 'c' } as const
  const names = new Map([
    ['a', 'tab-1'],
    ['b', 'tab-2'],
    ['c', 'tab-3'],
  ])
  expect(splitsRenamed([nested], names)).toEqual([
    { ...nested, first: { ...pair, first: 'tab-1', second: 'tab-2' }, second: 'tab-3' },
  ])
})
