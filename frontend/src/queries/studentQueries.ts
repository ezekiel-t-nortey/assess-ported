import { queryOptions } from '@tanstack/react-query'
import { fetchStudents } from '@/api/students'

export const studentKeys = {
  all: ['students'] as const,
  lists: () => [...studentKeys.all, 'list'] as const,
}

export const studentsQueryOptions = () =>
  queryOptions({
    queryKey: studentKeys.lists(),
    queryFn: fetchStudents,
  })
