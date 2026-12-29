import { expect, test } from 'vitest'
import { type BrowserRuntime, createWailsLinkOpener } from '../linkOpener'

class FakeBrowserRuntime implements BrowserRuntime {
  readonly opened: string[] = []

  async OpenURL(address: string) {
    this.opened.push(address)
  }
}

test('opens web addresses and nothing else', async () => {
  const runtime = new FakeBrowserRuntime()
  const links = createWailsLinkOpener(runtime)
  await links.open('https://example.org/docs?a=1')
  for (const address of ['file:///etc/passwd', 'javascript:alert(1)', 'ssh://host', 'docs']) {
    await expect(links.open(address)).rejects.toThrow(address)
  }
  expect(runtime.opened).toEqual(['https://example.org/docs?a=1'])
})
