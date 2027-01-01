import type { ApprovalRequest } from '../../types/approval/approval'

/**
 * What a request asks for, as it is shown.
 *
 * @example requestText(request) // "systemctl restart nginx"
 */
export function requestText({ parts }: Pick<ApprovalRequest, 'parts'>): string {
  return parts.map(({ text }) => text).join('')
}
