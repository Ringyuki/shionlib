import { friendsHead, FriendsPage } from '~/features/friends'
import type { Route } from './+types/friend-link'
import { pageMeta } from '~/shared/seo/seo'

export { friendsLoader as loader } from '~/features/friends/friends.server'

export function meta(args: Route.MetaArgs) {
  const [, lang] = args.matches
  return pageMeta(args, friendsHead(lang.loaderData))
}

export default function FriendLinkRoute({ loaderData }: Route.ComponentProps) {
  return <FriendsPage friends={loaderData.friends} />
}
