import { Inline } from '@hina-ui/react'
import { Shield, ShieldCheck } from 'lucide-react'
import { useTranslations } from 'use-intl'
import type { ScanOutcome } from '../inspection-facts'

export function ScanFact({ outcome }: { outcome: ScanOutcome }) {
  const t = useTranslations('inspection.facts')
  const Icon = outcome === 'clean' ? ShieldCheck : Shield
  return (
    <Inline
      as="span"
      gap="xs"
      align="center"
      wrap={false}
      className={outcome === 'clean' ? 'text-success-text' : undefined}
    >
      <Icon aria-hidden className="size-4 shrink-0" />
      {t('scanBrief', { outcome })}
    </Inline>
  )
}
