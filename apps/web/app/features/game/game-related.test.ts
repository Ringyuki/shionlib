import { describe, expect, it } from 'vitest'
import type { GameSummary } from './game'
import { otherWorks, relatedWorksLimit, type GameRelation } from './game-related'

const game = (id: number, count = 1): GameSummary => ({
  id,
  title_jp: `game ${id}`,
  title_zh: '',
  title_en: '',
  aliases: [],
  type: null,
  covers: [],
  intro_jp: '',
  intro_zh: '',
  intro_en: '',
  release_date: null,
  developers: [],
  resources: { count, downloads: 0, platforms: [], languages: [], latest: null },
  tags: [],
})

const relation = (id: number): GameRelation => ({
  id,
  relation: 'SEQUEL',
  to_game: game(id),
  to_game_id: id,
})

const ids = (games: readonly GameSummary[]) => games.map(({ id }) => id)

describe('otherWorks', () => {
  it('leaves out the game itself, its relations and games without resources', () => {
    const games = [game(1), game(2), game(3, 0), game(4)]
    expect(ids(otherWorks(games, 1, [relation(2)]))).toEqual([4])
  })

  it('keeps the order it was given and stops at the limit', () => {
    const games = Array.from({ length: 20 }, (_, index) => game(index + 1))
    expect(ids(otherWorks(games, 99, []))).toEqual(ids(games).slice(0, relatedWorksLimit))
  })
})
