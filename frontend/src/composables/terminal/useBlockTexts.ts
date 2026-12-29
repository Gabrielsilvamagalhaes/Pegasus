import { useI18n } from 'vue-i18n'
import type { BlockTexts } from '../../services/terminal/blocks/blockLayers'

/**
 * What the blocks of commands in a terminal say, for the module that draws them.
 *
 * @example const { copyOutput } = useBlockTexts()
 */
export function useBlockTexts(): BlockTexts {
  const { t } = useI18n()
  return {
    agent: t('blocks.agent'),
    copyOutput: t('blocks.copyOutput'),
    copySoFar: t('blocks.copySoFar'),
    copied: t('blocks.copied'),
    copyFailed: t('blocks.copyFailed'),
    exitCode: (code) => t('blocks.exitCode', { code }),
  }
}
