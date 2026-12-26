import { createFormatter, createTranslator } from 'use-intl/core'
import { gameHead, gamePath, gameTitle, type GameHeadData } from '~/features/game'
import { siteTimeZone } from '~/shared/i18n/site-time'
import { bbcodePlainText } from '~/shared/markup/bbcode'
import { clipped, shareImage, type HeadTexts, type PageHead } from '~/shared/seo/seo'
import { breadcrumbs } from '~/shared/seo/structured-data'
import { characterName, characterPath, type CastCredit, type CharacterContent } from './character'

const introOrder = {
  zh: ['intro_zh', 'intro_jp', 'intro_en'],
  en: ['intro_en', 'intro_jp', 'intro_zh'],
  ja: ['intro_jp', 'intro_zh', 'intro_en'],
} as const

export function characterHead({ character, works }: CharacterContent, texts: HeadTexts): PageHead {
  const { locale, messages } = texts
  const t = createTranslator({ locale, messages, namespace: 'character.seo' })
  const name = characterName(character, locale)
  const original = character.name_jp.trim()
  const named = original !== '' && original !== name ? t('named', { name, original }) : name
  const [appearance] = character.appearances ?? []
  const game =
    works.games.find(work => work.id === appearance?.game_id) ?? works.games.at(0) ?? undefined
  const title =
    game === undefined ? named : t('titled', { name: named, game: gameTitle(game, locale) })
  const actor = appearance?.actor?.trim() ?? ''
  const lead =
    game === undefined
      ? ''
      : actor === ''
        ? t('lead', { name, game: gameTitle(game, locale) })
        : t('voiced', { name, game: gameTitle(game, locale), actor })
  const intro = introOrder[locale].map(key => character[key].trim()).find(text => text !== '') ?? ''
  return {
    title,
    description: clipped(lead + bbcodePlainText(intro)),
    image: shareImage(`/character/${character.id}`, name),
    indexable: works.total > 0,
    structured: at => [
      breadcrumbs(at, [
        ...(game === undefined
          ? []
          : [{ name: gameTitle(game, locale), path: gamePath(locale, game.id) }]),
        { name, path: characterPath(locale, character.id) },
      ]),
    ],
  }
}

export function castHead(
  data: GameHeadData & { characters: readonly CastCredit[] },
  texts: HeadTexts,
): PageHead {
  const { locale, messages } = texts
  const t = createTranslator({ locale, messages, namespace: 'character.seo' })
  const format = createFormatter({ locale, timeZone: siteTimeZone })
  const names = data.characters.map(credit => characterName(credit.character, locale))
  const head = gameHead(data, texts, 'characters')
  return names.length === 0
    ? { ...head, indexable: false }
    : {
        ...head,
        description: clipped(
          t('cast', {
            game: gameTitle(data.header, locale),
            count: names.length,
            known: format.list(names.slice(0, 8)),
          }),
        ),
      }
}
