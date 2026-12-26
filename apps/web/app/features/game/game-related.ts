import type { GameDetails, GameSummary } from './game'

export type GameRelation = NonNullable<GameDetails['relations_from']>[number]

export type DeveloperWorks = { developer: { id: number; name: string }; games: GameSummary[] }

export const relatedWorksLimit = 12

export const relatedWorksRead = 48

export function otherWorks(
  games: readonly GameSummary[],
  gameId: number,
  relations: readonly GameRelation[],
): GameSummary[] {
  const shown = new Set([gameId, ...relations.map(relation => relation.to_game.id)])
  return games
    .filter(game => game.resources.count > 0 && !shown.has(game.id))
    .slice(0, relatedWorksLimit)
}
