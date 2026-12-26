import { queryOptions } from '@tanstack/react-query'
import {
  fetchSBAClasses,
  fetchSBAClassResults,
  fetchSBATeachers,
  fetchTeacherAssignments,
} from '@/api/sba'

export const sbaClassesQueryOptions = () => queryOptions({
  queryKey: ['sba', 'classes'],
  queryFn: fetchSBAClasses,
})

export const sbaClassResultsQueryOptions = (className: string) => queryOptions({
  queryKey: ['sba', 'results', className],
  queryFn: () => fetchSBAClassResults(className),
  enabled: Boolean(className),
})

export const sbaTeachersQueryOptions = (spreadsheetId: string) => queryOptions({
    queryKey: ['sba', 'teachers', spreadsheetId],
    queryFn: () => fetchSBATeachers(spreadsheetId),
    enabled: Boolean(spreadsheetId),
 })

export const sbaTeacherAssignmentsQueryOptions = () =>
  queryOptions({
    queryKey: ['sba', 'academic-teacher-assignments'],
    queryFn: fetchTeacherAssignments,
  })
