import { Empty, Stack } from '@hina-ui/react'
import { Upload } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { Link as RouterLink } from 'react-router'
import { useLocale, useTranslations } from 'use-intl'
import { DownloadArea } from '~/features/download'
import { gameTitle, type GameHeader } from '~/features/game'
import type { Inspection } from '~/features/inspection'
import { sitePaths } from '~/features/shell'
import { Button } from '~/shared/ui/button'
import type { Resource, ResourceViewer } from '../resource'
import type { MoyuEntry } from '../resource-listing'
import { useResourceListing } from '../use-resource-listing'
import { ListFilterSheet } from './list-filter-sheet'
import { ListToolbar } from './list-toolbar'
import { PatchList } from './patch-list'
import { ResourceCard } from './resource-card'

type ResourceListProps = {
  game: Pick<GameHeader, 'id' | 'title_zh' | 'title_jp' | 'title_en' | 'b_id' | 'v_id' | 'h_id'>
  resources: readonly Resource[]
  entries: readonly MoyuEntry[]
  inspections: readonly Inspection[]
  viewer: ResourceViewer | null
  downloadBanner?: ReactNode
}

export function ResourceList({
  game,
  resources,
  entries,
  inspections,
  viewer,
  downloadBanner,
}: ResourceListProps) {
  const t = useTranslations('resource')
  const locale = useLocale()
  const listing = useResourceListing(resources)
  const [filtering, setFiltering] = useState(false)
  return (
    <DownloadArea
      game={{ title: gameTitle(game, locale), b_id: game.b_id, v_id: game.v_id, h_id: game.h_id }}
      banner={downloadBanner}
    >
      <Stack gap="xl">
        <Stack gap="lg">
          {resources.length === 0 && (
            <Empty
              title={t('empty')}
              actions={
                <Button asChild loginRequired>
                  <RouterLink to={`${sitePaths(locale).upload}?game=${game.id}`}>
                    <Upload aria-hidden />
                    {t('uploadFirst')}
                  </RouterLink>
                </Button>
              }
            />
          )}
          {listing.tools && (
            <ListToolbar
              groups={listing.groups}
              filter={listing.filter}
              sort={listing.sort}
              onFilter={listing.setFilter}
              onSort={listing.setSort}
              onOpenFilters={() => setFiltering(true)}
            />
          )}
          {resources.length > 0 && listing.shown.length === 0 && (
            <Empty
              title={t('list.none')}
              actions={
                <Button size="sm" variant="outline" tone="neutral" onClick={listing.reset}>
                  {t('list.resetAll')}
                </Button>
              }
            />
          )}
          {listing.shown.map(resource => (
            <ResourceCard
              key={resource.id}
              resource={resource}
              inspections={inspections}
              gameId={game.id}
              viewer={viewer}
            />
          ))}
        </Stack>
        {entries.length > 0 && <PatchList entries={entries} />}
      </Stack>
      <ListFilterSheet
        open={filtering}
        onOpenChange={setFiltering}
        groups={listing.groups}
        filter={listing.filter}
        total={listing.shown.length}
        onChange={listing.setFilter}
      />
    </DownloadArea>
  )
}
