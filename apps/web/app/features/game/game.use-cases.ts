import type { ApiClient } from '~/shared/api/client'
import { worksPageSize, type GameHeader, type Works, type WorksOf } from './game'
import { ApiError } from '~/shared/api/error'
import { firstOrder, orderQuery, type GameOrder } from './game-order'
import { relatedWorksRead, type DeveloperWorks } from './game-related'
import { bangumiScore, scoreSites, vndbScore, type Scores } from './game-score'

export const scoreDeadline = 2000

export async function loadGamePage(api: ApiClient, id: number) {
  const params = { params: { path: { id } } }
  const [header, details, characters] = await Promise.all([
    api.get('/game/{id}/header', params),
    api.get('/game/{id}/details', params),
    api.get('/game/{id}/characters', params),
  ])
  return { header, details, characters: characters.characters ?? [] }
}

function inTime<Value>(answer: Promise<Value>): Promise<Value | undefined> {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(() => resolve(undefined), scoreDeadline)
    void answer.then(resolve, reject).finally(() => clearTimeout(timer))
  })
}

export async function loadScores(
  api: ApiClient,
  game: Pick<GameHeader, 'id' | 'b_id' | 'v_id'>,
): Promise<Scores> {
  const params = { params: { path: { id: game.id } } }
  const sources = new Set(scoreSites(game).map(site => site.source))
  const [bangumi, vndb] = await Promise.allSettled([
    sources.has('bangumi')
      ? inTime(api.get('/game/score/bangumi/{id}', params).then(bangumiScore))
      : undefined,
    sources.has('vndb')
      ? inTime(api.get('/game/score/vndb/{id}', params).then(vndbScore))
      : undefined,
  ])
  return { bangumi: settled(bangumi), vndb: settled(vndb) }
}

function settled<Value>(result: PromiseSettledResult<Value | undefined>): Value | undefined {
  return result.status === 'fulfilled' ? result.value : undefined
}

export async function loadWorks(
  api: ApiClient,
  of: WorksOf,
  page: number,
  order: GameOrder,
): Promise<Works> {
  const found = await api.get('/game/list', {
    params: {
      query: {
        ...worksQuery(of),
        page,
        pageSize: worksPageSize,
        ...orderQuery(order),
      },
    },
  })
  return { games: found.items ?? [], total: found.meta.totalItems, page, order }
}

export async function loadDeveloperWorks(
  api: ApiClient,
  gameId: number,
): Promise<DeveloperWorks | undefined> {
  try {
    const { developers } = await api.get('/game/{id}/header', { params: { path: { id: gameId } } })
    const developer = developers?.[0]?.developer
    if (developer === undefined) {
      return undefined
    }
    const found = await api.get('/game/list', {
      params: {
        query: {
          developer_id: developer.id,
          page: 1,
          pageSize: relatedWorksRead,
          ...orderQuery(firstOrder),
        },
      },
    })
    return { developer: { id: developer.id, name: developer.name }, games: found.items ?? [] }
  } catch (error) {
    if (error instanceof ApiError) {
      return undefined
    }
    throw error
  }
}

function worksQuery(of: WorksOf) {
  if ('developer' in of) {
    return { developer_id: of.developer }
  }
  return 'character' in of ? { character_id: of.character } : { translator_id: of.translator }
}

export async function countView(api: ApiClient, id: number) {
  await api.post('/game/{id}/view', { params: { path: { id } } })
}
