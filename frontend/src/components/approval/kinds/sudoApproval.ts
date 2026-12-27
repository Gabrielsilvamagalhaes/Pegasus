import SudoApprovalText from '../../sudo/SudoApprovalText.vue'
import type { ApprovalKindView } from '../approvalKinds'

/** A command that can run as root on a host whose login is not. */
export const sudoApproval: ApprovalKindView = {
  title: 'sudo.approval.title',
  body: SudoApprovalText,
}
