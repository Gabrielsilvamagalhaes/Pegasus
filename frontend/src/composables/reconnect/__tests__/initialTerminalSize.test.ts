import { expect, it } from 'vitest'

it('one constant says where every PTY starts', () => {
  const sources = import.meta.glob<string>(['../../../**/*.{vue,ts}', '!**/__tests__/**'], {
    query: '?raw',
    import: 'default',
    eager: true,
  })
  const literal = /\{\s*columns:\s*80,\s*rows:\s*24\s*\}/
  const spelling = Object.entries(sources)
    .filter(([, source]) => literal.test(source))
    .map(([path]) => path)
  expect(spelling).toEqual(['../../../types/terminal/initialSize.ts'])
})
