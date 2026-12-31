import { expect, it } from 'vitest'
import { pasteContent, readPaste } from '../pastedFiles'
import { clipboardData, screenshot } from './fakeClipboardData'

it.each([
  ['text', null],
  ['text', clipboardData([], { 'text/plain': 'hello' })],
  ['files', clipboardData([screenshot()])],
  ['files', clipboardData([screenshot()], { 'text/html': '<img>' })],
  ['files', clipboardData([screenshot()], { 'text/plain': '/a.png' })],
  // A cell of a spreadsheet, and a link of a browser.
  ['text', clipboardData([screenshot()], { 'text/plain': '7', 'text/html': '<b>7</b>' })],
  ['text', clipboardData([], { 'text/plain': 'https://a.b', 'text/uri-list': 'https://a.b' })],
  // An image and copied files in WebKitGTK.
  ['images', clipboardData([])],
  ['images', clipboardData([], { 'text/html': '<img>' })],
  ['copiedFiles', clipboardData([], { 'text/uri-list': '' })],
])('takes a paste for %s', (content, clipboard) => {
  expect(pasteContent(clipboard)).toBe(content)
})

it('reads the content, and names an image that has no name of its own', async () => {
  const log = new File(['full'], 'app.log', { type: 'text/plain' })
  const photo = new File(['jpg'], 'cat.jpg', { type: 'image/jpeg' })
  expect(await readPaste([screenshot(), log, photo], 'Pasted image')).toEqual({
    files: [
      { name: 'Pasted image', data: btoa('png') },
      { name: 'app.log', data: btoa('full') },
      { name: 'cat.jpg', data: btoa('jpg') },
    ],
    refusals: [],
  })
})

it('does not read what is larger than any file can be', async () => {
  const film = new File([''], 'film.mkv')
  const size = 20 * 1024 * 1024 + 1
  Object.defineProperty(film, 'size', { value: size })
  expect(await readPaste([film], '')).toEqual({
    files: [],
    refusals: [{ name: 'film.mkv', reason: 'too_large', size }],
  })
})
