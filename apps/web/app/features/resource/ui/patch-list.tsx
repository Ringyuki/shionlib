import { Button, DataList, Link, Stack, Text } from '@hina-ui/react'
import { ExternalLink } from 'lucide-react'
import { useState } from 'react'
import { useTranslations } from 'use-intl'
import { foldedPatches, moyuSite, patchesByDownloads, type MoyuEntry } from '../resource-listing'
import { PatchRow } from './patch-row'

export function PatchList({ entries }: { entries: readonly MoyuEntry[] }) {
  const t = useTranslations('resource.moyu')
  const [opened, setOpened] = useState(false)
  const patches = patchesByDownloads(entries)
  const shown = opened ? patches : foldedPatches(patches)
  return (
    <Stack as="section" gap="xs" className="border-x border-transparent">
      <Text size="sm" tone="muted" className="px-4 sm:px-6">
        {t.rich('credit', {
          site: chunks => (
            <Link
              href={moyuSite}
              target="_blank"
              rel="noreferrer"
              tone="neutral"
              className="text-muted inline-flex items-center gap-1 [&_svg]:size-3.5"
            >
              {chunks}
              <ExternalLink aria-hidden />
            </Link>
          ),
        })}
      </Text>
      <DataList items={shown} itemKey="id" label={t('label')} divided={false} itemClass="py-px">
        {({ item }) => <PatchRow entry={item} />}
      </DataList>
      {shown.length < patches.length && (
        <Button
          variant="link"
          tone="neutral"
          size="sm"
          className="mx-4 self-start sm:mx-6"
          onClick={() => setOpened(true)}
        >
          {t('all', { total: patches.length })}
        </Button>
      )}
    </Stack>
  )
}
