import ApprovalText from '../ApprovalText.vue'
import type { ApprovalKindView } from '../approvalKinds'

/** A command to run, which is shown as its exact text. */
export const commandApproval: ApprovalKindView = {
  title: 'approval.command.title',
  body: ApprovalText,
}
