import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeCredentialService } from '../../../services/credentials/__tests__/FakeCredentialService'
import { credentialServiceKey } from '../../../services/credentials/credentialService'
import { FakeReconnectService } from '../../../services/reconnect/__tests__/FakeReconnectService'
import { reconnectServiceKey } from '../../../services/reconnect/reconnectService'
import { FakeTerminalScreen } from '../../../services/terminal/__tests__/FakeTerminalScreen'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { terminalScreenKey } from '../../../services/terminal/terminalScreen'
import { terminalServiceKey } from '../../../services/terminal/terminalService'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { PasswordLogin, TerminalSessionId } from '../../../types/terminal/terminal'
import CredentialLayer from '../../credentials/CredentialLayer.vue'
import { typeKeys, useControlledTime, wait } from '../../secretentry/__tests__/windowKeyboard'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TerminalWorkspace from '../../terminal/TerminalWorkspace.vue'
import ReconnectOverlay from '../ReconnectOverlay.vue'

/** A connection stays pending until the test lets the server answer. */
class SlowTerminalService extends FakeTerminalService {
  arrive: () => void = () => {}
  /** The backend may tell of the session before the call that opened it returns. */
  announcesFirst = false

  override async openWithPassword(login: PasswordLogin): Promise<TerminalSessionId> {
    this.logins.push(login)
    return new Promise((resolve) => {
      this.arrive = () => {
        if (this.announcesFirst) this.announce(liveSession('new'))
        resolve('new')
      }
    })
  }
}

/** A screen with the textarea a real terminal reads the keyboard from. */
class WiredScreen extends FakeTerminalScreen {
  private readonly input = document.createElement('textarea')

  constructor(container: HTMLElement) {
    super()
    container.append(this.input)
    this.input.addEventListener('keydown', ({ key }) => this.type(key === 'Enter' ? '\r' : key))
  }

  override focus(): void {
    this.input.focus()
  }
}

/** A window, guard included, on a quick connection whose link dropped. */
async function mountDroppedTab() {
  const terminal = new SlowTerminalService()
  const pinia = createPinia()
  setActivePinia(pinia)
  const window = defineComponent(() => () => [
    h(TerminalWorkspace, { overlays: [ReconnectOverlay] }),
    h(CredentialLayer),
  ])
  const provide = {
    ...terminalFakes().provide,
    [terminalServiceKey as symbol]: terminal,
    [terminalScreenKey as symbol]: (container: HTMLElement) => new WiredScreen(container),
    [credentialServiceKey as symbol]: new FakeCredentialService(),
    [reconnectServiceKey as symbol]: new FakeReconnectService(),
  }
  const global = { plugins: [pinia, createTranslations()], provide }
  const wrapper = mount(window, { global, attachTo: document.body })
  const tabs = useTabStore()
  tabs.activate(tabs.adopt(terminal, liveSession('old')))
  await flushPromises()
  terminal.end('connection_lost', 'old')
  await wait()
  return { terminal, wrapper, tabs }
}

type Dropped = Awaited<ReturnType<typeof mountDroppedTab>>

/** Points and clicks as a mouse does, in a task of its own. */
async function pointAt({ wrapper }: Dropped, selector: string): Promise<void> {
  const element = wrapper.get<HTMLElement>(selector).element
  element.dispatchEvent(new Event('pointerdown', { bubbles: true }))
  element.focus()
  element.click()
  await wait(1)
}

async function pointAtPassword(dropped: Dropped): Promise<void> {
  if (!dropped.wrapper.find('.reconnect input[type=password]').exists()) {
    await pointAt(dropped, '.reconnect [name=reconnect]')
  }
  await pointAt(dropped, '.reconnect input[type=password]')
}

describe('the keyboard while a quick connection reconnects', () => {
  beforeEach(useControlledTime)
  afterEach(() => {
    vi.useRealTimers()
    document.body.innerHTML = ''
  })

  it.each([false, true])(
    'gives the new shell nothing of a password being typed again (announced first: %s)',
    async (announced) => {
      const dropped = await mountDroppedTab()
      dropped.terminal.announcesFirst = announced
      await pointAtPassword(dropped)
      await typeKeys('s3cret\n')
      await typeKeys('s3c')
      dropped.terminal.arrive()
      await wait()
      await typeKeys('ret\n')
      expect(dropped.terminal.logins.map((login) => login.password)).toEqual(['s3cret'])
      expect(dropped.tabs.tabs[0]?.sessionId).toBe('new')
      expect(dropped.terminal.typed).toEqual([])
      expect(dropped.wrapper.find('.interrupted').exists()).toBe(true)
    },
  )

  it('gives the new shell the keys once the user points at it', async () => {
    const dropped = await mountDroppedTab()
    await pointAtPassword(dropped)
    await typeKeys('s3cret\n')
    dropped.terminal.arrive()
    await wait()
    expect(dropped.wrapper.find('.interrupted').exists()).toBe(false)
    await pointAt(dropped, '.screen textarea')
    await typeKeys('ls')
    expect(dropped.terminal.typed.join('')).toBe('ls')
  })

  it('asks for no password until the user asks to reconnect', async () => {
    const { wrapper } = await mountDroppedTab()
    expect(wrapper.find('input[type=password]').exists()).toBe(false)
  })

  it('leaves the question when the user gives up', async () => {
    const dropped = await mountDroppedTab()
    await pointAtPassword(dropped)
    await pointAt(dropped, '.reconnect [name=dismiss-credential]')
    expect(dropped.wrapper.find('input[type=password]').exists()).toBe(false)
    expect(dropped.wrapper.find('.interrupted').exists()).toBe(false)
    expect(dropped.terminal.logins).toEqual([])
  })
})
