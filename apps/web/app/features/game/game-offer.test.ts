import { describe, expect, it } from 'vitest'
import { headlineOffer, type Offered } from './game-offer'

function offered(
  platform: string[],
  language: string[],
  translation: Offered['translation'] = null,
): Offered {
  return { platform, language, translation }
}

describe('headlineOffer', () => {
  it('has nothing to say without resources', () => {
    expect(headlineOffer([], 'zh')).toBeUndefined()
  })

  it('names the devices of the version it names, not of every resource', () => {
    const resources = [offered(['win'], ['jp']), offered(['and'], ['zh'], 'group')]
    expect(headlineOffer(resources, 'zh')).toEqual({ version: 'group', devices: ['and'] })
  })

  it('puts a translation by a group before an official one, and both before the rest', () => {
    const group = offered(['win'], ['zh'], 'group')
    const official = offered(['win'], ['zh-hant'], 'official')
    const machine = offered(['win'], ['zh'], 'machine')
    expect(headlineOffer([machine, official, group], 'zh')?.version).toBe('group')
    expect(headlineOffer([machine, official], 'zh')?.version).toBe('official')
    expect(headlineOffer([machine], 'zh')?.version).toBe('translated')
  })

  it('counts every computer as one device and names it first', () => {
    expect(headlineOffer([offered(['and', 'mac', 'win', 'lin'], ['jp'])], 'zh')).toEqual({
      version: 'original',
      devices: ['pc', 'and'],
    })
  })

  it('looks for the language of the reader', () => {
    const resources = [offered(['win'], ['en'], 'official')]
    expect(headlineOffer(resources, 'zh')?.version).toBe('original')
    expect(headlineOffer(resources, 'en')?.version).toBe('official')
  })
})
