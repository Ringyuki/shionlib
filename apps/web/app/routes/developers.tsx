import { adPage } from '~/features/ad'
import { developersHead, DevelopersPage } from '~/features/developer'
import type { Route } from './+types/developers'
import { pageMeta } from '~/shared/seo/seo'

export const handle = adPage

export { developersLoader as loader } from '~/features/developer/developer.server'

export function meta(args: Route.MetaArgs) {
  const [, lang] = args.matches
  return pageMeta(args, developersHead(lang.loaderData))
}

export default function DevelopersRoute({ loaderData }: Route.ComponentProps) {
  return <DevelopersPage developers={loaderData} />
}
