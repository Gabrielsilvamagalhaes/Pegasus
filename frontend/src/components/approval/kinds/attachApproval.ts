import AttachRequest from '../../share/AttachRequest.vue'
import type { ApprovalKindView } from '../approvalKinds'

/** A tab of the user that the agent asks for, which the user chooses. */
export const attachApproval: ApprovalKindView = {
  title: 'share.attach.title',
  body: AttachRequest,
}
