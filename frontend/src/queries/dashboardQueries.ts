import { queryOptions, useQuery } from '@tanstack/react-query'
import { getDashboardData, getAcademicPerformance } from '@/api/dashboard'




export const dashboardQueryOptions = () =>
  queryOptions({
    queryKey: ['dashboard'],
    queryFn: getDashboardData,
  })

export function useDashboard() {
  return useQuery(dashboardQueryOptions())
}


export const academicPerformanceQueryOptions = () =>
  queryOptions({
    queryKey: ['dashboard', 'academicPerformance'],
    queryFn: getAcademicPerformance,
  })

export function useAcademicPerformance() {
  return useQuery(academicPerformanceQueryOptions())
}
