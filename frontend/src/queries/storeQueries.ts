import { queryOptions, useQuery } from '@tanstack/react-query'
import { getAcademicYears } from '@/api/store'
import { GetAppStore, GetSchoolInformation } from '../../wailsjs/go/api/AssessAPI'


export const academicYearsQueryOptions = () =>
    queryOptions({
      queryKey: ['app', 'academicYears'],
      queryFn: getAcademicYears,
    })


    export function useAcademicSettings() {
      return useQuery({
        queryKey: ['settings'],
        // queryFn: window.api.getSettings
        // refetchOnWindowFocus:true
      })
    }

    const appStoreQueryOptions = () =>
      queryOptions({
        queryKey: ['store'],
        queryFn: GetAppStore,
        // refetchOnWindowFocus:true
        refetchOnWindowFocus:false,
        staleTime: 1000 * 60 * 60 *24,
        // networkMode: 'offline'
      })
    export function useAppStore() {
      return useQuery(appStoreQueryOptions())
    }


export function useSchoolInformation() {

  return useQuery({
    queryKey: ['schoolInformation'],
    queryFn: GetSchoolInformation,
    refetchOnWindowFocus:false,
    // staleTime: 1000 * 60 * 60 *24,
  })
}
