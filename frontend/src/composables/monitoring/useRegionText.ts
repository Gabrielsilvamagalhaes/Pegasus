import { useI18n } from 'vue-i18n'
import type { ServerRegion } from '../../types/monitoring/monitoring'

/** The words for a region: the place, and in parentheses how its provider calls it. */
export interface RegionText {
  place: string
  told: string
}

/**
 * Returns a function that names a region with the country in words. A region without a
 * name shows as its provider writes it.
 *
 * @example const regionText = useRegionText(); regionText(region).place
 */
export function useRegionText(): (region: ServerRegion) => RegionText {
  const { t, locale } = useI18n()

  function placeOf({ city, country }: ServerRegion): string {
    if (!country) return ''
    const name = new Intl.DisplayNames([locale.value], { type: 'region' }).of(country) ?? country
    // Singapore is both.
    return city && city !== name ? t('monitoring.region.place', { city, country: name }) : name
  }

  return (region) => {
    const { provider, code } = region
    const place = placeOf(region)
    if (!place) return { place: code || t('monitoring.region.unknown'), told: '' }
    return { place, told: provider ? t('monitoring.region.told', { provider, code }) : '' }
  }
}
