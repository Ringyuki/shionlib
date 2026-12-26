import { Stack } from '@hina-ui/react'
import { adsIn, DownloadBanner } from '~/features/ad'
import { loadDeveloperWorks, RelatedGames } from '~/features/game'
import { loadGameInspections } from '~/features/inspection'
import { loadMoyuEntries, ResourceList } from '~/features/resource'
import { idParam } from '~/shared/route/params'
import { routeLoader } from '~/shared/route/route.server'
import type { Route } from './+types/game.resources'

export { keptThroughSearch as shouldRevalidate } from '~/shared/route/revalidation'

export function loader(args: Route.LoaderArgs) {
  const id = idParam(args.params.id)
  return routeLoader(args, async api => {
    const [entries, inspections, works] = await Promise.all([
      loadMoyuEntries(api, id),
      loadGameInspections(api, id),
      loadDeveloperWorks(api, id),
    ])
    return { entries, inspections, works }
  })
}

export default function GameResources({ matches, loaderData }: Route.ComponentProps) {
  const [, , site, , game] = matches
  return (
    <Stack gap="xl">
      <ResourceList
        game={game.loaderData.header}
        resources={game.loaderData.resources}
        entries={loaderData.entries}
        inspections={loaderData.inspections}
        viewer={site.loaderData.viewer}
        downloadBanner={<DownloadBanner ads={adsIn(game.loaderData.ads, 'download')} />}
      />
      <RelatedGames
        gameId={game.loaderData.header.id}
        relations={game.loaderData.details.relations_from ?? []}
        works={loaderData.works}
      />
    </Stack>
  )
}
