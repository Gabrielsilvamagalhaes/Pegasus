import type { TabProgram } from '../../types/terminal/terminal'

/**
 * The feature that has the words for a program of a tab, under `<feature>.tab`.
 *
 * @example t(`${programFeature(program)}.tab.${program.kind}`, { host })
 */
export function programFeature({ kind }: TabProgram): 'docker' | 'systemd' {
  return kind === 'service-logs' ? 'systemd' : 'docker'
}
