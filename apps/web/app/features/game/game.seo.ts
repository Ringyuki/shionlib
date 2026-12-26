import { createFormatter, createTranslator } from 'use-intl/core'
import { labelOf } from '~/shared/i18n/labels'
import { siteTimeZone } from '~/shared/i18n/site-time'
import {
  clipped,
  shareImage,
  type HeadTexts,
  type PageHead,
  type StructuredData,
} from '~/shared/seo/seo'
import { breadcrumbs } from '~/shared/seo/structured-data'
import { bbcodePlainText } from '~/shared/markup/bbcode'
import {
  developerNames,
  gamePath,
  gameTitle,
  isExplicit,
  originalTitle,
  preferredIntro,
  primaryCover,
  releaseDate,
  type GameDetails,
  type GameHeader,
  type GameTab,
} from './game'
import { distinct, headlineOffer, type Offer, type Offered } from './game-offer'

const machineTranslated = /^（机器翻译）\s*/

const searchedTabs: readonly GameTab[] = ['resources', 'characters']

export type GameHeadData = {
  header: GameHeader
  details: GameDetails
  resources: readonly Offered[]
}

function downloadOf({ version, devices }: Offer, { locale, messages }: HeadTexts): string {
  const t = createTranslator({ locale, messages, namespace: 'game.seo' })
  const names = { ...messages.game.platform, ...messages.game.seo.device }
  const named = devices.map(device => labelOf(names, device)).join('+')
  return version === 'original' && named === ''
    ? t('download.plain')
    : t(`download.${version}`, { devices: named }).trim()
}

export function gameHeadTitle({ header, resources }: GameHeadData, texts: HeadTexts): string {
  const { locale, messages } = texts
  const t = createTranslator({ locale, messages, namespace: 'game.seo' })
  const title = gameTitle(header, locale)
  const original = originalTitle(header, locale)
  const offer = headlineOffer(resources, locale)
  if (offer === undefined) {
    return original === undefined ? t('record', { title }) : t('recordOf', { title, original })
  }
  const download = downloadOf(offer, texts)
  return original === undefined
    ? t('offer', { title, download })
    : t('offerOf', { title, download, original })
}

function creditOf({ header }: GameHeadData, { locale, messages }: HeadTexts): string {
  const t = createTranslator({ locale, messages, namespace: 'game.seo' })
  const format = createFormatter({ locale, timeZone: siteTimeZone })
  const developers = format.list(developerNames(header))
  const released = releaseDate(header)
  const date = released === undefined ? '' : format.dateTime(released, { dateStyle: 'long' })
  if (developers !== '' && date !== '') {
    return t('madeOn', { developers, date })
  }
  if (developers !== '') {
    return t('made', { developers })
  }
  return date === '' ? '' : t('released', { date })
}

function openingOf(data: GameHeadData, texts: HeadTexts): string {
  const { locale, messages } = texts
  const { header, resources } = data
  const t = createTranslator({ locale, messages, namespace: 'game.seo' })
  const title = gameTitle(header, locale)
  const credit = creditOf(data, texts)
  if (resources.length === 0) {
    return credit === '' ? '' : t('subject', { title }) + credit
  }
  const format = createFormatter({ locale, timeZone: siteTimeZone })
  const platforms = distinct(resources.flatMap(resource => resource.platform ?? []))
  const languages = distinct(resources.flatMap(resource => resource.language ?? []))
  const offered = t('resources', {
    title,
    count: resources.length,
    platforms: format.list(platforms.map(key => labelOf(messages.game.platform, key))),
    languages: format.list(languages.map(key => labelOf(messages.game.seo.language, key))),
  })
  return offered + credit
}

export function gameHeadDescription(data: GameHeadData, texts: HeadTexts): string {
  const intro = bbcodePlainText(preferredIntro(data.details, texts.locale))
  return clipped(openingOf(data, texts) + intro.replace(machineTranslated, ''))
}

function videoGame(
  data: GameHeadData,
  texts: HeadTexts,
  at: (path: string) => string,
): StructuredData {
  const { header } = data
  const { locale, messages } = texts
  const cover = primaryCover(header)
  const released = releaseDate(header)
  const original = originalTitle(header, locale)
  return {
    '@type': 'VideoGame',
    name: gameTitle(header, locale),
    alternateName: distinct([
      ...(original === undefined ? [] : [original]),
      ...(header.aliases ?? []),
    ]),
    url: at(gamePath(locale, header.id)),
    description: gameHeadDescription(data, texts),
    gamePlatform: (header.platform ?? []).map(key => labelOf(messages.game.platform, key)),
    author: developerNames(header).map(name => ({ '@type': 'Organization', name })),
    ...(released === undefined ? {} : { datePublished: released.toISOString().slice(0, 10) }),
    ...(cover === undefined || cover.masked || isExplicit(cover) ? {} : { image: cover.url }),
  }
}

export function gameHead(
  data: GameHeadData,
  texts: HeadTexts,
  tab: GameTab = 'resources',
): PageHead {
  const { header } = data
  const { locale, messages } = texts
  return {
    title:
      tab === 'resources'
        ? gameHeadTitle(data, texts)
        : `${gameTitle(header, locale)} ${messages.game.tabs[tab]}`,
    description: gameHeadDescription(data, texts),
    image: shareImage(`/game/${header.id}`, gameTitle(header, locale)),
    indexable: searchedTabs.includes(tab),
    structured: at => [
      ...(tab === 'resources' ? [videoGame(data, texts, at)] : []),
      breadcrumbs(at, [
        { name: messages.library.title, path: `/${locale}/game` },
        { name: gameTitle(header, locale), path: gamePath(locale, header.id) },
      ]),
    ],
  }
}
