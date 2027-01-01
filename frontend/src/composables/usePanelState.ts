// SPDX-License-Identifier: AGPL-3.0-or-later
import { computed } from 'vue'
import { useQueryState } from './useUrlState'

// An absent or obsolete link must still select a real pane.
export function usePanelState<const T extends string>(
  key: string, fallback: T, options: readonly T[],
) {
  const query = useQueryState(key, fallback)
  return computed<T>({
    get: () => options.find(v => v === query.value) ?? fallback,
    set: v => { query.value = v },
  })
}
