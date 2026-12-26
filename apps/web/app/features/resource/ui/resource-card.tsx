import { Card, Divider, Inline, Stack, Text } from '@hina-ui/react'
import { Link } from 'react-router'
import { useLocale, useTranslations } from 'use-intl'
import { DownloadButton } from '~/features/download'
import type { Inspection } from '~/features/inspection'
import { entryCard } from '~/shared/ui/entry-link'
import { RichText } from '~/shared/ui/rich-text'
import {
  awaitedVolumes,
  downloadable,
  resourceAnchor,
  rightsOver,
  type Resource,
  type ResourceViewer,
} from '../resource'
import { inspectionOf, resourcePath } from '../resource-page'
import { CardFacts } from './card-facts'
import { CardFiles } from './card-files'
import { CardFoot } from './card-foot'
import { FileState } from './file-state'
import { ResourceMenu } from './resource-menu'
import { ResourceTags } from './resource-tags'

type ResourceCardProps = {
  resource: Resource
  inspections: readonly Inspection[]
  gameId: number
  viewer: ResourceViewer | null
}

export function ResourceCard({ resource, inspections, gameId, viewer }: ResourceCardProps) {
  const t = useTranslations('resource')
  const locale = useLocale()
  const files = resource.files ?? []
  const [first, ...rest] = files
  const sole = rest.length === 0 ? first : undefined
  const awaited = awaitedVolumes(resource)
  return (
    <Card
      as="article"
      padded={false}
      id={resourceAnchor(resource.id)}
      className="relative scroll-mt-24 overflow-visible"
    >
      <Stack className={entryCard.cover}>
        <Link
          to={resourcePath(locale, resource.id)}
          prefetch="intent"
          aria-label={t('open', { name: first?.file_name ?? '', others: rest.length })}
          className={entryCard.link}
        />
      </Stack>
      <Stack gap="none" className={entryCard.content}>
        <Stack gap="lg" className="p-4 sm:p-6">
          <Inline justify="between" align="start" gap="md" wrap={false}>
            <ResourceTags resource={resource} size="lg" />
            <Stack className="-me-2 shrink-0">
              <ResourceMenu
                resource={resource}
                gameId={gameId}
                rights={rightsOver(resource, viewer)}
                files={files}
              />
            </Stack>
          </Inline>
          {sole === undefined ? (
            <CardFiles
              resourceId={resource.id}
              files={files}
              inspections={inspections}
              awaited={awaited}
            />
          ) : (
            <Stack gap="md">
              <Inline gap="sm" align="center" className="gap-y-1">
                <Text size="lg" weight="semibold" className="min-w-0 break-words">
                  {sole.file_name}
                </Text>
                <FileState file={sole} awaited={awaited} />
              </Inline>
              <CardFacts file={sole} inspection={inspectionOf(sole, inspections)} />
            </Stack>
          )}
          {resource.note !== undefined && <RichText document={resource.note} className="text-sm" />}
        </Stack>
        <Divider decorative />
        <CardFoot
          resource={resource}
          action={
            sole !== undefined && (
              <DownloadButton
                resourceId={resource.id}
                file={sole}
                disabled={!downloadable(sole)}
                size="md"
                block
                className="max-sm:w-full"
              />
            )
          }
        />
      </Stack>
    </Card>
  )
}
