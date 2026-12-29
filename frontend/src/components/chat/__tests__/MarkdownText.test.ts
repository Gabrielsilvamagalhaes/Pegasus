import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { FakeLinkOpener } from '../../../services/window/__tests__/FakeLinkOpener'
import { linkOpenerKey } from '../../../services/window/linkOpener'
import MarkdownText from '../MarkdownText.vue'

function draw(text: string) {
  const clipboard = new FakeTerminalClipboard()
  const links = new FakeLinkOpener()
  const wrapper = mount(MarkdownText, {
    props: { text, clipboard },
    global: { plugins: [createTranslations()], provide: { [linkOpenerKey as symbol]: links } },
  })
  return { wrapper, clipboard, links }
}

it('draws the marks of the agent', () => {
  const { wrapper } = draw('# Disk\nIt is **full** of `a.log`:\n1. one\n2. *two*\n\n> why\n\n---')
  const html = wrapper.html().replace(/\s+/g, ' ')
  for (const part of ['<strong>full</strong>', '<code>a.log</code>', '<em>two</em>', '<hr']) {
    expect(html).toContain(part)
  }
  expect(wrapper.get('h3').text()).toBe('Disk')
  expect(wrapper.findAll('ol > li')).toHaveLength(2)
  expect(wrapper.get('blockquote').text()).toBe('why')
})

it('never makes an element of what the agent wrote', () => {
  const written = '<img src=x onerror=alert(1)><script>x</script> ![a](https://e.test/a.png)'
  const { wrapper } = draw(written)
  expect(wrapper.find('img, script, a').exists()).toBe(false)
  expect(wrapper.text()).toContain('<img src=x onerror=alert(1)>')
})

it('shows where a link leads and opens it with a click alone', async () => {
  const { wrapper, links } = draw('[your bank](https://evil.test/x) or https://e.test/docs.')
  expect(wrapper.text()).toBe('your bank (https://evil.test/x) or https://e.test/docs.')
  expect(links.opened).toEqual([])
  await wrapper.get('[role=link]').trigger('click')
  expect(links.opened).toEqual(['https://evil.test/x'])
})

it('copies a block of code', async () => {
  const { wrapper, clipboard } = draw('```sh\nls -l\n```')
  const copy = wrapper.get('button')
  expect(copy.attributes('aria-label')).toBe('Copy')
  await copy.trigger('click')
  expect(clipboard.text).toBe('ls -l')
})
