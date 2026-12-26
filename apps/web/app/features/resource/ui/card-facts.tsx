import {
  CopyButton,
  DescriptionDetails,
  DescriptionList,
  DescriptionTerm,
  Grid,
  Inline,
  Text,
} from '@hina-ui/react'
import type { ReactNode } from 'react'
import { useTranslations } from 'use-intl'
import { ScanFact, scanOutcome, type Inspection } from '~/features/inspection'
import { useBytes } from '~/shared/i18n/use-bytes'
import { fileState, shortHash, type ResourceFile } from '../resource'
import { digestsOf } from '../resource-page'

type CardFactsProps = { file: ResourceFile; inspection: Inspection | undefined }

export function CardFacts({ file, inspection }: CardFactsProps) {
  const t = useTranslations('resource')
  const facts = useTranslations('inspection.facts')
  const bytes = useBytes()
  const [digest] = digestsOf(file)
  const outcome = fileState(file) === 'passed' ? scanOutcome(inspection) : undefined
  return (
    <Grid className="grid-cols-2 gap-x-6 gap-y-3 sm:flex sm:flex-wrap sm:gap-x-10">
      <Fact term={facts('size')}>{bytes(file.file_size)}</Fact>
      {inspection?.status === 'ready' && (
        <>
          <Fact term={facts('unpacked')}>{bytes(inspection.size)}</Fact>
          <Fact term={facts('contents')}>
            {t('card.contents', {
              files: inspection.files,
              discs: inspection.discs?.length ?? 0,
            })}
          </Fact>
        </>
      )}
      {outcome !== undefined && (
        <Fact term={facts('scan')}>
          <ScanFact outcome={outcome} />
        </Fact>
      )}
      {digest !== undefined && (
        <Fact term={digest.name}>
          <Inline as="span" gap="none" align="center" wrap={false} className="-mt-[3px] -mb-[5px]">
            <Text as="span" size="sm" className="font-mono">
              {shortHash(digest.value)}
            </Text>
            <CopyButton text={digest.value} label={t('copyHash')} size="sm" />
          </Inline>
        </Fact>
      )}
    </Grid>
  )
}

function Fact({ term, children }: { term: string; children: ReactNode }) {
  return (
    <DescriptionList className="gap-0 text-sm">
      <DescriptionTerm className="text-muted text-xs font-normal">{term}</DescriptionTerm>
      <DescriptionDetails className="text-fg font-medium tabular-nums">
        {children}
      </DescriptionDetails>
    </DescriptionList>
  )
}

export function CardFactsLine({ file, inspection }: CardFactsProps) {
  const t = useTranslations('resource.card')
  const bytes = useBytes()
  const facts = [
    bytes(file.file_size),
    ...(inspection?.status === 'ready'
      ? [
          t('unpacked', { size: bytes(inspection.size) }),
          t('contents', { files: inspection.files, discs: inspection.discs?.length ?? 0 }),
        ]
      : []),
  ]
  return (
    <Inline gap="md" className="gap-y-0.5">
      {facts.map(fact => (
        <Text key={fact} as="span" size="sm" tone="muted" className="tabular-nums">
          {fact}
        </Text>
      ))}
    </Inline>
  )
}
