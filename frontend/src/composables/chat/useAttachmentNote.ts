import { useI18n } from 'vue-i18n'
import { longSize } from '../../services/files/fileSize'
import type { ChatAttachment } from '../../types/chat/attachment'

/**
 * Returns what stands below the name of an attached file: its kind and its size. With the
 * picture of an image, the kind is its format.
 *
 * @example const noteOf = useAttachmentNote(); noteOf(file, picture) // 'PNG · 184.0 KB'
 */
export function useAttachmentNote(): (file: ChatAttachment, picture: string) => string {
  const { t } = useI18n()
  return ({ kind, size }, picture) => {
    const format = /^data:image\/(\w+)/.exec(picture)?.[1]?.toUpperCase()
    return t('attachments.note', {
      kind: format ?? t(`attachments.kinds.${kind}`),
      size: longSize(size),
    })
  }
}
