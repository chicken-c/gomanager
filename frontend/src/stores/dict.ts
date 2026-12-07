import { defineStore } from 'pinia'
import { reactive } from 'vue'
import { dictApi } from '@/api/dict'
import type { DictItem } from '@/types/api'

export const useDictStore = defineStore('dict', () => {
  const dictMap = reactive<Record<string, DictItem[]>>({})

  async function loadDict(typeCode: string, force = false): Promise<DictItem[]> {
    if (!force && dictMap[typeCode]) {
      return dictMap[typeCode]
    }
    const res = await dictApi.listItemsByCode(typeCode)
    dictMap[typeCode] = res.data || []
    return dictMap[typeCode]
  }

  function getItem(typeCode: string, value: string | number): DictItem | undefined {
    const items = dictMap[typeCode] || []
    return items.find((i) => i.value === String(value))
  }

  return { dictMap, loadDict, getItem }
})
