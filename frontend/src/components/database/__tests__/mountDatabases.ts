import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeDatabaseService } from '../../../services/database/__tests__/FakeDatabaseService'
import { FakeQueryBookService } from '../../../services/database/__tests__/FakeQueryBookService'
import { fakeSqlEditors } from '../../../services/database/__tests__/FakeSqlEditor'
import { databaseServiceKey } from '../../../services/database/databaseService'
import { queryBookServiceKey } from '../../../services/database/queryBookService'
import { sqlEditorKey } from '../../../services/database/sqlEditor'
import { type PaintSql, sqlPainterKey } from '../../../services/database/sqlPainter'
import { FakeWindowCloseService } from '../../../services/tabs/__tests__/FakeWindowCloseService'
import { windowCloseServiceKey } from '../../../services/tabs/windowCloseService'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { terminalClipboardKey } from '../../../services/terminal/terminalClipboard'
import type { DatabaseConnection } from '../../../types/database/connection'
import ViewLayer from '../../tabs/ViewLayer.vue'
import DatabaseEditorLayer from '../DatabaseEditorLayer.vue'
import DatabaseSection from '../DatabaseSection.vue'
import QueryBookDialogs from '../QueryBookDialogs.vue'
import UnappliedChangesDialog from '../UnappliedChangesDialog.vue'

/** Gives every word a look of its own, so that a test sees that it was painted. */
const paintWords: PaintSql = (text) =>
  text.split(/(\s+)/).map((word) => ({ text: word, look: word.trim() && `w-${word.length}` }))

/** The parts of the window that databases are in. */
const window = defineComponent(() => () => [
  h(DatabaseSection),
  h(ViewLayer),
  h(DatabaseEditorLayer),
  h(UnappliedChangesDialog),
  h(QueryBookDialogs),
])

/** Mounts the sidebar, the tabs, the form and the question about lost changes. */
export async function mountDatabases(
  saved: DatabaseConnection[] = [],
  service = new FakeDatabaseService(saved),
  book = new FakeQueryBookService(),
) {
  const clipboard = new FakeTerminalClipboard()
  const closing = new FakeWindowCloseService()
  const { editors, load } = fakeSqlEditors()
  const provide = {
    [databaseServiceKey as symbol]: service,
    [queryBookServiceKey as symbol]: book,
    [sqlEditorKey as symbol]: load,
    [sqlPainterKey as symbol]: async () => paintWords,
    [terminalClipboardKey as symbol]: clipboard,
    [windowCloseServiceKey as symbol]: closing,
  }
  const wrapper = mount(window, {
    attachTo: document.body,
    global: { plugins: [createTranslations()], provide },
  })
  await flushPromises()
  const has = (name: string) => wrapper.find(`[name=${name}]`).exists()
  const click = async (name: string) => {
    await wrapper.get(`[name=${name}]`).trigger('click')
    await flushPromises()
  }
  const cellAt = (row: number, column: number) => {
    const cell = wrapper.findAll('tr.values')[row]?.findAll('td')[column]
    if (!cell) throw new Error(`no cell in row ${row}, column ${column}`)
    return cell
  }
  /** Opens the first connection and its table `orders`. */
  const openOrders = async () => {
    await click('open-connection')
    await wrapper.get('[data-table=orders]').trigger('click')
    await flushPromises()
  }
  /** Types in a cell that is not picked yet. */
  const typeIn = async (row: number, column: number, text: string) => {
    await cellAt(row, column).trigger('click')
    await cellAt(row, column).trigger('click')
    const field = wrapper.get('[name=cell-value]')
    await field.setValue(text)
    await field.trigger('keydown', { key: 'Enter' })
    await flushPromises()
  }
  return {
    wrapper,
    service,
    book,
    clipboard,
    closing,
    editors,
    has,
    click,
    cellAt,
    openOrders,
    typeIn,
  }
}
