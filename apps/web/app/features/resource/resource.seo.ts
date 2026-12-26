import { createFormatter, createTranslator } from 'use-intl/core'
import { gamePath, gameTitle } from '~/features/game'
import { byteSize } from '~/shared/i18n/bytes'
import { labelOf } from '~/shared/i18n/labels'
import { siteTimeZone } from '~/shared/i18n/site-time'
import { publicText } from '~/shared/richtext/rich-text'
import { clipped, shareImage, type HeadTexts, type PageHead } from '~/shared/seo/seo'
import { breadcrumbs } from '~/shared/seo/structured-data'
import type { ResourcePage, ResourceTab } from './resource-page'
import { fileState, type Resource } from './resource'

function sizeOf(bytes: number, { locale }: HeadTexts): string {
  const size = byteSize(bytes)
  const format = createFormatter({ locale, timeZone: siteTimeZone })
  return `${format.number(size.value, { maximumFractionDigits: size.unit === 'B' ? 0 : 2 })} ${size.unit}`
}

function downloadable(resource: Resource): boolean {
  return (resource.files ?? []).some(file => fileState(file) === 'passed')
}

function creditsOf({ translators }: Resource, { locale }: HeadTexts): string {
  const format = createFormatter({ locale, timeZone: siteTimeZone })
  return format.list((translators ?? []).map(credit => credit.name))
}

function platformsOf({ platform }: Resource, { messages }: HeadTexts): string {
  return (platform ?? []).map(key => labelOf(messages.game.platform, key)).join('/')
}

function languagesOf({ language }: Resource, { messages }: HeadTexts): string {
  return (language ?? []).map(key => labelOf(messages.game.seo.language, key)).join('/')
}

function words(...parts: readonly string[]): string {
  return parts.filter(part => part !== '').join(' ')
}

export function resourceHeadTitle({ resource, game }: ResourcePage, texts: HeadTexts): string {
  const { locale, messages } = texts
  const t = createTranslator({ locale, messages, namespace: 'resource.seo' })
  const languages = languagesOf(resource, texts)
  const offered = downloadable(resource)
  const edition =
    languages === ''
      ? offered
        ? t('download')
        : ''
      : t(offered ? 'editionDownload' : 'edition', { languages })
  const named = words(gameTitle(game, locale), platformsOf(resource, texts), edition)
  const names = creditsOf(resource, texts)
  return names === '' ? named : t('credited', { words: named, names })
}

function descriptionOf({ resource, game }: ResourcePage, texts: HeadTexts): string {
  const { locale, messages } = texts
  const t = createTranslator({ locale, messages, namespace: 'resource.seo' })
  const files = resource.files ?? []
  const languages = languagesOf(resource, texts)
  const lead = t('lead', {
    title: gameTitle(game, locale),
    edition: words(
      platformsOf(resource, texts),
      languages === '' ? '' : t('edition', { languages }),
    ),
    offer: downloadable(resource) ? 'yes' : 'no',
    count: files.length,
    size: sizeOf(
      files.reduce((total, file) => total + file.file_size, 0),
      texts,
    ),
    form: resource.form === null ? 'none' : messages.resource.formName[resource.form],
    names: creditsOf(resource, texts) || 'none',
  })
  return clipped(lead + (resource.note ? publicText(resource.note) : ''))
}

export function resourceHead(
  page: ResourcePage,
  texts: HeadTexts,
  tab: ResourceTab = 'contents',
): PageHead {
  const { resource, game } = page
  const { locale, messages } = texts
  const title = resourceHeadTitle(page, texts)
  return {
    title: tab === 'contents' ? title : `${title} ${messages.resource.page.tabs[tab]}`,
    description: descriptionOf(page, texts),
    image: shareImage(`/resource/${resource.id}`, gameTitle(game, locale)),
    indexable: tab === 'contents',
    structured: at => [
      breadcrumbs(at, [
        { name: messages.library.title, path: `/${locale}/game` },
        { name: gameTitle(game, locale), path: gamePath(locale, game.id) },
        { name: title, path: `/${locale}/resource/${resource.id}` },
      ]),
    ],
  }
}
