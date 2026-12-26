import { GetStudents, ImportStudentsFromExcel, AddStudent, UpdateStudent, DeleteStudent, DeleteStudents } from '../../wailsjs/go/api/AssessAPI'
import { OpenFileDialog } from '../../wailsjs/go/main/App'
import type { api, domain } from '../../wailsjs/go/models'



export interface Student {
  student_id: string
  full_name: string
  class: string
  gender: string
  created_at: number
  updated_at: number
}



export async function fetchStudents(): Promise<Student[]> {
  const students = await GetStudents()

  return students as Student[]
}


export async function addStudent(student: domain.StudentInput): Promise<string> {
  const result = await AddStudent(student)
  return result
}



export async function importStudentsFromExcel(): Promise<api.ImportStudentsResult> {
  const filePath = await OpenFileDialog()
  const result = await ImportStudentsFromExcel(filePath)
  return result
}

export async function updateStudent(student: domain.StudentInput): Promise<string> {
  const result = await UpdateStudent(student)
  return result
}

export async function deleteStudent(student: domain.StudentInput): Promise<string> {
  const result = await DeleteStudent(student)
  return result
}



export async function deleteStudents( students: domain.StudentInput[]): Promise<string> {
  const result = await DeleteStudents(students)
  return result
}
