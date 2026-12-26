import { Avatar, cn, Inline, Link, Stack, Text, Time } from '@hina-ui/react'
import { ExternalLink } from 'lucide-react'
import { useMessages, useTranslations } from 'use-intl'
import { labelOf } from '~/shared/i18n/labels'
import { useBytes } from '~/shared/i18n/use-bytes'
import { entryLink } from '~/shared/ui/entry-link'
import type { MoyuEntry } from '../resource-listing'

export function PatchRow({ entry }: { entry: MoyuEntry }) {
  const t = useTranslations('resource')
  const labels = useMessages()
  const bytes = useBytes()
  const { kind: kinds } = labels.resource.list
  const name = entry.name === '' ? kinds[entry.kind] : entry.name
  const facts = [
    ...(entry.name === '' ? [] : [kinds[entry.kind]]),
    ...(entry.platform ?? []).map(platform => labelOf(labels.game.platform, platform)),
    ...(entry.language ?? []).map(language => labelOf(labels.game.language, language)),
    ...(entry.translation === 'machine' ? [labels.resource.translationName.machine] : []),
    ...(entry.model === null ? [] : [entry.model]),
    ...(entry.translator === null ? [] : [entry.translator]),
  ]
  return (
    <Link
      href={entry.url}
      target="_blank"
      rel="noreferrer"
      tone="neutral"
      aria-label={t('moyu.open', { name })}
      className={cn(entryLink, 'flex items-center gap-4 px-4 py-2 sm:px-6')}
    >
      <Stack gap="none" className="min-w-0 flex-1">
        <Text size="sm" className="line-clamp-2 break-words lg:line-clamp-1">
          {name}
        </Text>
        <Inline gap="sm" className="gap-y-0">
          {facts.map((fact, index) => (
            <Text key={index} as="span" size="xs" tone="faint" className="max-w-full" truncate>
              {fact}
            </Text>
          ))}
        </Inline>
      </Stack>
      <Inline gap="md" align="center" wrap={false} className="shrink-0 tabular-nums max-md:hidden">
        <Inline gap="xs" align="center" wrap={false} className="w-28 min-w-0">
          {entry.publisher !== null && (
            <>
              <Avatar
                src={entry.publisher.avatar ?? undefined}
                name={entry.publisher.name}
                size="sm"
                className="size-4.5 shrink-0 text-[0.5rem]"
              />
              <Text size="xs" tone="faint" truncate>
                {entry.publisher.name}
              </Text>
            </>
          )}
        </Inline>
        <Text size="xs" tone="faint" className="w-22 text-end">
          {t('downloads', { count: entry.downloads })}
        </Text>
        <Text size="xs" tone="faint" className="w-20 text-end">
          {t.rich('updated', { time: () => <Time value={entry.updated} format="relative" /> })}
        </Text>
      </Inline>
      <Text size="xs" tone="muted" className="w-18 shrink-0 text-end tabular-nums">
        {entry.size === null ? '' : bytes(entry.size)}
      </Text>
      <ExternalLink aria-hidden className="text-faint size-3.5 shrink-0" />
    </Link>
  )
}
