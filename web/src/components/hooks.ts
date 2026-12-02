import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { reportQuery } from '../api'
import type { Search } from '../routes'

export const useReport = () => useSuspenseQuery(reportQuery).data

/** Returns a function that merges values into the current search params. */
export function useSetSearch() {
  const navigate = useNavigate()
  return (patch: Partial<Search>, replace = false) =>
    navigate({ to: '.', search: (prev: Search) => ({ ...prev, ...patch }), replace })
}
