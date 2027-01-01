/** Every version of Pegasus on GitHub. */
export const releasesAddress = 'https://github.com/Gabrielsilvamagalhaes/Pegasus/releases'

/**
 * The page of one version on GitHub.
 *
 * @example links.open(releaseAddress('0.11.0'))
 */
export function releaseAddress(version: string): string {
  return `${releasesAddress}/tag/v${encodeURIComponent(version)}`
}
