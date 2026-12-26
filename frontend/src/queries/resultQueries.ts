import { queryOptions } from '@tanstack/react-query'
import {
  fetchClassResults,
  type ResultFilters,
} from '@/api/results'

export const classResultsQueryOptions = (filters: ResultFilters) =>
  queryOptions({
    queryKey: [
      'results',
      'class',
      filters.Class,
      filters.Term,
      filters.AcademicYear,
    ],
    queryFn: () => fetchClassResults(filters),
    enabled: Boolean(
      filters.Class &&
      filters.Term &&
      filters.AcademicYear
    ),
  })
