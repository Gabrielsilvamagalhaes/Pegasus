// @vitest-environment node
import { readFileSync } from 'node:fs'
import { expect, test } from 'vitest'
import { fillWords, openingPage } from '../openingPage'

const page = readFileSync(new URL('../../index.html', import.meta.url), 'utf8')

test('the page has the texts and a script that runs without the bundle', async () => {
  const transform = openingPage().transformIndexHtml as (page: string) => Promise<string>
  const filled = await transform(page)
  expect(filled).toContain('Opening Pegasus…')
  expect(filled).not.toContain('{{')
  const script = /<script>([\s\S]*?)<\/script>/.exec(filled)?.[1] ?? ''
  expect(script).toContain('function bootOpening(')
  expect(script).not.toMatch(/^\s*(import|export) /m)
  expect(() => new Function(script)).not.toThrow()
})

test('a text that is not there stops the build', () => {
  expect(() => fillWords('{{opening.gone}}')).toThrow('invalid text in index.html: gone')
})
