import { expect, test } from 'vitest'
import { container, stopped } from '../../../services/docker/__tests__/FakeDockerService'
import { groupContainers } from '../containerGroups'

const everything = { text: '', condition: null }
const all = [
  container('lone'),
  container('web-api', { project: 'web', folder: '/srv/web' }),
  container('blog-db', { project: 'blog', ...stopped }),
  container('web-db', { project: 'web', folder: '/srv/web', image: 'postgres:17', ...stopped }),
]

test('puts containers under their project, and the ones without one last', () => {
  const groups = groupContainers(all, everything)
  expect(groups.map(({ project }) => project)).toEqual(['blog', 'web', ''])
  expect(groups[1]).toMatchObject({ folder: '/srv/web' })
  expect(groups[1]?.up.map(({ name }) => name)).toEqual(['web-api'])
  expect(groups[1]?.down.map(({ name }) => name)).toEqual(['web-db'])
})

test.each([
  ['POSTGRES', ['web-db']],
  ['blog', ['blog-db']],
  [' lone ', ['lone']],
  ['nothing like it', []],
])('the filter %j finds %j', (filter, names) => {
  const shown = groupContainers(all, { ...everything, text: filter }).flatMap(
    (group) => group.shown,
  )
  expect(shown.map(({ name }) => name)).toEqual(names)
})

test('the filter hides containers of a project and still acts on all of them', () => {
  const [web] = groupContainers(all, { ...everything, text: 'postgres' })
  expect(web?.shown).toHaveLength(1)
  expect(web?.up).toHaveLength(1)
  expect(web?.down).toHaveLength(1)
})

test('a state leaves the others out, together with the text', () => {
  const namesIn = (text: string) =>
    groupContainers(all, { text, condition: 'stopped' }).flatMap(({ shown }) =>
      shown.map(({ name }) => name),
    )
  expect(namesIn('')).toEqual(['blog-db', 'web-db'])
  expect(namesIn('web')).toEqual(['web-db'])
})
