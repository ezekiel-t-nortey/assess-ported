import { useMutation, useQueryClient } from '@tanstack/react-query'
import {
  addStudent,
  updateStudent,
  deleteStudent,
  deleteStudents,
  importStudentsFromExcel,
} from '@/api/students'
import { studentKeys } from '@/queries/studentQueries'

export function useAddStudent() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: addStudent,

    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: studentKeys.all,
      })
    },
  })
}


export function useUpdateStudent() {
    const queryClient = useQueryClient()

    return useMutation({
      mutationFn: updateStudent,

      onSuccess: async () => {
        await queryClient.invalidateQueries({
          queryKey: studentKeys.all,
        })
      },
    })
}

// Delete one student
export function useDeleteStudent() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: deleteStudent,

    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: studentKeys.all,
      })
    },
  })
}

// Delete multiple students
export function useDeleteStudents() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: deleteStudents,

    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: studentKeys.all,
      })
    },
  })
}

export function useImportStudentsFromExcel() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: importStudentsFromExcel,

    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: studentKeys.all,
      })
    },
  })
}


