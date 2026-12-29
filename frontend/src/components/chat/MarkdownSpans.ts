import { type FunctionalComponent, h, type VNodeChild } from 'vue'
import type { MarkdownSpan } from '../../composables/chat/markdownText'

type OpenLink = (address: string) => void

/** As a browser reads it: letters that look like others show what they are. */
const plainAddress = (address: string) => URL.parse(address)?.href ?? address

/** The address always shows: the words of a link are whatever the agent wrote. */
function drawLink(address: string, words: VNodeChild[], openLink: OpenLink): VNodeChild {
  const shown = plainAddress(address)
  const isAddress = words.length === 1 && (words[0] === address || words[0] === shown)
  const link = h(
    'button',
    { type: 'button', role: 'link', class: 'link', onClick: () => openLink(shown) },
    isAddress ? shown : words,
  )
  return isAddress ? link : [link, ` (${shown})`]
}

function draw(span: MarkdownSpan, openLink: OpenLink): VNodeChild {
  switch (span.type) {
    case 'text':
      return span.text
    case 'code':
      return h('code', span.text)
    case 'link':
      return drawLink(span.address, drawAll(span.spans, openLink), openLink)
    case 'strong':
      return h('strong', drawAll(span.spans, openLink))
    case 'emphasis':
      return h('em', drawAll(span.spans, openLink))
  }
}

function drawAll(spans: readonly MarkdownSpan[], openLink: OpenLink): VNodeChild[] {
  return spans.map((span) => draw(span, openLink))
}

/**
 * Draws the text of a paragraph. Everything the agent wrote becomes a text node, never
 * HTML, and a link is a button: only a click opens it.
 *
 * @example <MarkdownSpans :spans="readSpans('**full**')" :open-link="open" />
 */
export const MarkdownSpans: FunctionalComponent<{
  spans: readonly MarkdownSpan[]
  openLink: OpenLink
}> = ({ spans, openLink }) => drawAll(spans, openLink)
MarkdownSpans.props = ['spans', 'openLink']
