import type { Component } from 'vue'
import type { ApprovalKind, ApprovalRequest } from '../../types/approval/approval'
import { attachApproval } from './kinds/attachApproval'
import { commandApproval } from './kinds/commandApproval'
import { inputApproval } from './kinds/inputApproval'
import { sudoApproval } from './kinds/sudoApproval'
import { transferApproval } from './kinds/transferApproval'

/**
 * Shows what is asked. It gets the `request` and whether it is `shown`, and emits
 * `read` with whether the user had all of it in view: until then nothing can be
 * approved. One that lets the user choose a tab emits that too, and the approval names
 * the tab.
 */
export type ApprovalBody = Component<{ request: ApprovalRequest; shown: boolean }>

/** How the requests of one kind are shown. */
export interface ApprovalKindView {
  /** The i18n key of the title. */
  title: string
  body: ApprovalBody
}

/**
 * Every kind of request the prompt can show. A feature adds one file in `kinds/`
 * and one line here (docs/adr/0001). The backend decides which kinds can be
 * allowed for good.
 *
 * @example input: inputApproval,
 */
export const approvalKindViews: Readonly<Partial<Record<ApprovalKind, ApprovalKindView>>> = {
  attach: attachApproval,
  command: commandApproval,
  transfer: transferApproval,
  sudo: sudoApproval,
  input: inputApproval,
}

/**
 * How to show a kind, or null for one this window does not know. The object also
 * answers for the names it inherits, such as "constructor", which are no kinds.
 *
 * @example const view = viewOfKind(request.kind)
 */
export function viewOfKind(kind: ApprovalKind): ApprovalKindView | null {
  return Object.hasOwn(approvalKindViews, kind) ? (approvalKindViews[kind] ?? null) : null
}
