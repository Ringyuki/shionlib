import { adPage } from '~/features/ad'
import { releasesHead, ReleasesPage } from '~/features/release'
import type { Route } from './+types/releases'
import { pageMeta } from '~/shared/seo/seo'

export const handle = adPage

export { releasesLoader as loader } from '~/features/release/release.server'

export function meta(args: Route.MetaArgs) {
  const [, lang] = args.matches
  return pageMeta(args, args.loaderData && releasesHead(args.loaderData, lang.loaderData))
}

export default function ReleasesRoute({ loaderData }: Route.ComponentProps) {
  return <ReleasesPage releases={loaderData} />
}
