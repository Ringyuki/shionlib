import { cn, Divider, Grid, Inline, Stack, Text } from '@hina-ui/react'
import { Fragment } from 'react'
import { DownloadButton } from '~/features/download'
import type { Inspection } from '~/features/inspection'
import { downloadable, type AwaitedVolumes, type ResourceFile } from '../resource'
import { fileGroups } from '../resource-page'
import { CardFactsLine } from './card-facts'
import { FileState } from './file-state'

type CardFilesProps = {
  resourceId: number
  files: readonly ResourceFile[]
  inspections: readonly Inspection[]
  awaited: AwaitedVolumes | undefined
}

export function CardFiles({ resourceId, files, inspections, awaited }: CardFilesProps) {
  const rows = fileGroups(files, inspections).flatMap(group =>
    group.files.map((file, index) => ({
      file,
      inspection: index === 0 ? group.inspection : undefined,
    })),
  )
  return (
    <Stack gap="none" role="list">
      {rows.map(({ file, inspection }, index) => (
        <Fragment key={file.id}>
          {index > 0 && <Divider decorative />}
          <Grid
            role="listitem"
            className={cn(
              'items-center gap-x-8 gap-y-3 py-4 sm:grid-cols-[minmax(0,1fr)_auto]',
              index === 0 && 'pt-0',
              index === rows.length - 1 && 'pb-0',
            )}
          >
            <Stack gap="xs" className="min-w-0">
              <Inline gap="sm" align="center" className="gap-y-1">
                <Text weight="medium" className="min-w-0 break-words">
                  {file.file_name}
                </Text>
                <FileState file={file} awaited={awaited} />
              </Inline>
              <CardFactsLine file={file} inspection={inspection} />
            </Stack>
            <DownloadButton resourceId={resourceId} file={file} disabled={!downloadable(file)} />
          </Grid>
        </Fragment>
      ))}
    </Stack>
  )
}
