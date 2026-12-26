import { Cast, castHead } from '~/features/character'
import { pageMeta } from '~/shared/seo/seo'
import type { Route } from './+types/game.characters'

export function meta(args: Route.MetaArgs) {
  const [, lang, , , game] = args.matches
  return pageMeta(args, castHead(game.loaderData, lang.loaderData))
}

export default function GameCharactersRoute({ matches }: Route.ComponentProps) {
  const [, , , , game] = matches
  return <Cast credits={game.loaderData.characters} />
}
