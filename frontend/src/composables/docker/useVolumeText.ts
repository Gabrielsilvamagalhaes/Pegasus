import { useI18n } from 'vue-i18n'
import { roundSize } from '../../services/files/fileSize'
import type { DockerVolume } from '../../types/docker/docker'
import { isNamedVolume, shortVolumeName } from './volumeNames'

/** Volumes in words. */
export interface VolumeText {
  title(volume: DockerVolume): string
  /** The project that made it, and when. Its folder when Docker told neither. */
  origin(volume: DockerVolume): string
  /** What they take together, empty when that is not known of one of them. */
  size(volumes: readonly DockerVolume[]): string
}

function dayText(created: string): string {
  const day = new Date(created)
  if (Number.isNaN(day.getTime())) return ''
  return day.toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' })
}

/**
 * Writes what is known of volumes.
 *
 * @example const { title, origin, size } = useVolumeText()
 */
export function useVolumeText(): VolumeText {
  const { t } = useI18n()
  return {
    title: ({ name }) =>
      isNamedVolume(name) ? name : t('docker.volumes.unnamed', { id: shortVolumeName(name) }),
    origin: ({ project, created, folder }) => {
      const maker = project && t('docker.volumes.project', { name: project })
      return [maker, dayText(created)].filter(Boolean).join(', ') || folder
    },
    size: (volumes) => {
      if (!volumes.length || volumes.some(({ size }) => size < 0)) return ''
      return roundSize(volumes.reduce((sum, { size }) => sum + size, 0))
    },
  }
}
