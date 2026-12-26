import { Avatar, Grid, Inline, Link, Text, Time, useImageResolver } from '@hina-ui/react'
import { Clock, Download, MessageCircle } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link as RouterLink } from 'react-router'
import { useFormatter, useLocale, useTranslations } from 'use-intl'
import type { Resource } from '../resource'
import { resourcePath } from '../resource-page'

export function CardFoot({ resource, action }: { resource: Resource; action: ReactNode }) {
  const t = useTranslations('resource')
  const locale = useLocale()
  const format = useFormatter()
  const resolveImage = useImageResolver()
  const { creator } = resource
  return (
    <Grid className="items-center gap-x-6 gap-y-3 px-4 py-3 sm:min-h-15 sm:grid-cols-[minmax(0,1fr)_auto] sm:px-6">
      <Inline gap="lg" align="center" className="gap-y-1 [&_svg]:size-3.5 [&_svg]:text-faint">
        <Inline gap="xs" align="center" wrap={false}>
          <Avatar
            src={creator.avatar === null ? undefined : resolveImage(creator.avatar, 'image')}
            name={creator.name}
            size="sm"
          />
          <Text size="sm" tone="muted">
            {creator.name}
          </Text>
        </Inline>
        <Inline gap="xs" align="center" wrap={false}>
          <Clock aria-hidden />
          <Text size="sm" tone="muted">
            {t.rich('updated', {
              time: () => <Time value={resource.updated} format="relative" />,
            })}
          </Text>
        </Inline>
        <Inline gap="xs" align="center" wrap={false}>
          <Download aria-hidden />
          <Text size="sm" tone="muted" className="tabular-nums">
            {t('downloads', { count: resource.downloads })}
          </Text>
        </Inline>
        {resource.comments > 0 && (
          <Link asChild tone="neutral" className="text-muted inline-flex items-center gap-1">
            <RouterLink
              to={resourcePath(locale, resource.id, 'comments')}
              prefetch="intent"
              aria-label={t('comments', { count: resource.comments })}
            >
              <MessageCircle aria-hidden />
              <Text as="span" size="sm" tone="muted" className="tabular-nums">
                {format.number(resource.comments)}
              </Text>
            </RouterLink>
          </Link>
        )}
      </Inline>
      {action}
    </Grid>
  )
}
