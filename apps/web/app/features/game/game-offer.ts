import type { Schema } from '~/shared/api/types'
import type { Locale } from '~/shared/i18n/locale'

export type Offered = Pick<Schema<'DownloadResourceDTO'>, 'platform' | 'language' | 'translation'>

export type OfferVersion = 'group' | 'official' | 'translated' | 'original'

export type Offer = { version: OfferVersion; devices: string[] }

const readerLanguages: Readonly<Record<Locale, readonly string[]>> = {
  zh: ['zh', 'zh-hant'],
  en: ['en'],
  ja: [],
}

const computers: readonly string[] = ['win', 'mac', 'lin']

export function distinct(values: readonly string[]): string[] {
  return [...new Set(values)]
}

function devicesOf(resources: readonly Offered[]): string[] {
  const devices = distinct(
    resources
      .flatMap(resource => resource.platform ?? [])
      .map(platform => (computers.includes(platform) ? 'pc' : platform)),
  )
  return devices.includes('pc') ? ['pc', ...devices.filter(device => device !== 'pc')] : devices
}

export function headlineOffer(resources: readonly Offered[], locale: Locale): Offer | undefined {
  if (resources.length === 0) {
    return undefined
  }
  const readable = resources.filter(resource =>
    (resource.language ?? []).some(language => readerLanguages[locale].includes(language)),
  )
  for (const version of ['group', 'official'] as const) {
    const found = readable.filter(resource => resource.translation === version)
    if (found.length > 0) {
      return { version, devices: devicesOf(found) }
    }
  }
  return readable.length > 0
    ? { version: 'translated', devices: devicesOf(readable) }
    : { version: 'original', devices: devicesOf(resources) }
}
