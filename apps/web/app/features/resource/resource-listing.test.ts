import { describe, expect, it } from 'vitest'
import type { Resource } from './resource'
import {
  filterCount,
  filterGroups,
  foldedPatches,
  listOf,
  noFilter,
  offered,
  patchesByDownloads,
  pick,
  type ListFilter,
  type MoyuEntry,
} from './resource-listing'

const file = (size: number): NonNullable<Resource['files']>[number] => ({
  id: size,
  type: 1,
  file_name: 'game.7z',
  original_name: null,
  canonical_name: false,
  file_size: size,
  file_url: null,
  s3_file_key: null,
  hash_algorithm: 'blake3',
  file_hash: 'a'.repeat(64),
  file_status: 3,
  stage: 'stored',
  rejection: null,
  is_virus_false_positive: false,
  malware_scan_cases: null,
  creator: { id: 7, name: 'mikan', avatar: null, is_sponsor: false },
  latest_history: null,
  uploaded: '2026-01-01T00:00:00Z',
  sha256: null,
  inspection_id: null,
})

const resource = (
  id: number,
  facts: Partial<Resource> = {},
  sizes: number[] = [100],
): Resource => ({
  id,
  platform: ['win'],
  language: ['jp'],
  simulator: null,
  downloads: 0,
  creator: { id: 7, name: 'mikan', avatar: null, is_sponsor: false },
  published_at: '2026-01-01T00:00:00Z',
  created: '2026-01-01T00:00:00Z',
  updated: '2026-01-01T00:00:00Z',
  comments: 0,
  files: sizes.map(file),
  missing_volumes: [],
  volumes_deadline: null,
  translation: null,
  translators: [],
  patch_version: null,
  release_url: null,
  edition: null,
  edition_name: null,
  form: null,
  extras: [],
  canonical_name: false,
  ...facts,
})

const entry = (id: string, facts: Partial<MoyuEntry> = {}): MoyuEntry => ({
  id,
  kind: 'patch',
  name: `patch ${id}`,
  size: 10,
  language: ['zh'],
  platform: ['win'],
  translation: 'machine',
  translator: null,
  model: null,
  downloads: 0,
  url: `https://www.moyu.moe/resource/${id}`,
  updated: '2026-01-01T00:00:00Z',
  publisher: null,
  ...facts,
})

const only = (filter: Partial<ListFilter>): ListFilter => ({ ...noFilter, ...filter })

const ids = (items: readonly { id: number | string }[]) => items.map(item => item.id)

describe('listOf', () => {
  it('reads what a resource is narrowed and sorted by', () => {
    const [listed] = listOf([
      resource(1, { translation: 'group', language: ['zh', 'jp'], downloads: 3 }, [100, 50]),
    ])
    expect(listed).toMatchObject({
      language: ['zh', 'jp'],
      translation: ['group'],
      platform: ['win'],
      downloads: 3,
      size: 150,
    })
  })

  it('takes a resource in Japanese only, or without a word on it, as not translated', () => {
    const [none, unknown, empty] = listOf([
      resource(1, { translation: 'none' }),
      resource(2),
      resource(3, {}, []),
    ])
    expect(none?.translation).toEqual([])
    expect(unknown?.translation).toEqual([])
    expect(empty?.size).toBeUndefined()
  })
})

describe('filterGroups', () => {
  it('offers what the list holds, in a fixed order, and leaves out a group with one value', () => {
    const items = listOf([
      resource(1, { language: ['jp'] }),
      resource(2, { language: ['en', 'zh'] }),
      resource(3, { language: ['zh-hant'] }),
    ])
    expect(filterGroups(items)).toEqual([
      { name: 'language', options: ['zh', 'zh-hant', 'en', 'jp'] },
    ])
  })

  it('offers nothing for a list that agrees on everything', () => {
    expect(filterGroups(listOf([resource(1), resource(2)]))).toEqual([])
  })

  it('offers the translations and the platforms that differ', () => {
    const items = listOf([
      resource(1, { translation: 'official', platform: ['and', 'win'] }),
      resource(2, { translation: 'group' }),
      resource(3, { translation: 'machine' }),
    ])
    expect(filterGroups(items)).toEqual([
      { name: 'translation', options: ['official', 'group', 'machine'] },
      { name: 'platform', options: ['win', 'and'] },
    ])
  })
})

describe('pick', () => {
  const items = listOf([
    resource(1, { updated: '2026-03-01T00:00:00Z', downloads: 5 }, [300]),
    resource(2, { updated: '2026-05-01T00:00:00Z', downloads: 9, language: ['zh'] }, [200, 200]),
    resource(3, { updated: '2026-01-01T00:00:00Z', downloads: 7, translation: 'group' }, []),
  ])

  it('sorts by the last change, by downloads and by size, with an unknown size last', () => {
    expect(ids(pick(items, noFilter, 'updated'))).toEqual([2, 1, 3])
    expect(ids(pick(items, noFilter, 'downloads'))).toEqual([2, 3, 1])
    expect(ids(pick(items, noFilter, 'smallest'))).toEqual([1, 2, 3])
    expect(ids(pick(items, noFilter, 'largest'))).toEqual([2, 1, 3])
  })

  it('takes any choice within a group and every group at once', () => {
    expect(ids(pick(items, only({ language: ['zh', 'jp'] }), 'updated'))).toEqual([2, 1, 3])
    expect(pick(items, only({ language: ['zh'], translation: ['group'] }), 'updated')).toEqual([])
  })
})

describe('offered', () => {
  it('drops the choices a list no longer offers', () => {
    const groups = filterGroups(listOf([resource(1), resource(2, { language: ['zh'] })]))
    const filter = only({ platform: ['and'], language: ['zh'] })
    expect(offered(filter, groups)).toEqual(only({ language: ['zh'] }))
    expect(filterCount(offered(filter, groups))).toBe(1)
    expect(filterCount(noFilter)).toBe(0)
  })
})

describe('the patches of the other site', () => {
  const entries = Array.from({ length: 7 }, (_, index) =>
    entry(String(index), { downloads: index * 10 }),
  )

  it('come with the most downloaded first', () => {
    expect(ids(patchesByDownloads(entries)).slice(0, 3)).toEqual(['6', '5', '4'])
    expect(entries[0]?.id).toBe('0')
  })

  it('are folded only when more than one would be hidden', () => {
    expect(foldedPatches(entries)).toHaveLength(5)
    expect(foldedPatches(entries.slice(1))).toHaveLength(6)
  })
})
