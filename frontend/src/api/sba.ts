import {

    GetSBAClasses,
    GetSBAClassResults,
    GetSBAResults,
    AssignSBATeacher,
    GetSBATeachers,
    RemoveSBATeacher,
    GetTeacherAssignments,
    AssignSBAAcademicTeacher,
    RemoveSBAAcademicTeacher,

  } from '../../wailsjs/go/api/AssessAPI'


export interface SBAClass {
  name: string
  spreadsheetId: string
}

export interface SBAStudentResult {
  studentId: string
  fullName: string
  subjectScores: Record<string, number>
  total: number
  average: number
  rawScore: number
  aggregate: number
  position: string
}

export interface SBAClassResults {
  class: string
  subjects: string[]
  students: SBAStudentResult[]
}

export interface SBAIndividualResult {
  studentId: string
  fullName: string
  gender: string
  test1: number
  groupWork: number
  test2: number
  project: number
  subTotal: number
  classScore: number
  exam: number
  examScore: number
  totalScore: number
  grade: string
  position: string
  remarks: string
}

export interface SBASubjectResult {
  classAverage: number
  boysAverage: number
  girlsAverage: number
  students: SBAIndividualResult[]
}

export interface SBAResultsResponse {
  term: string
  academicYear: string
  _class: string
  results: Record<string, SBASubjectResult>
}

export interface SBATeacher {
  email: string
  name: string
  role: string
}

export interface SBATeacherAssignment {
  className: string
  teacherName: string
  teacherEmail: string
  subject: string
}




  export async function fetchSBAClasses(): Promise<SBAClass[]> {
    return (await GetSBAClasses()) as SBAClass[]
  }

  export async function fetchSBAClassResults(
    className: string,
  ): Promise<SBAClassResults> {
    return (await GetSBAClassResults(className)) as SBAClassResults
  }

  export async function fetchSBAResults(
    className: string,
    term: string,
    academicYear: string,
  ): Promise<SBAResultsResponse> {
    return (await GetSBAResults(
      className,
      term,
      academicYear,
    )) as SBAResultsResponse
  }

  export async function assignSBATeacher(spreadsheetId: string, teacherEmail: string): Promise<void> {

    return AssignSBATeacher(spreadsheetId, teacherEmail)
  }

  export async function fetchSBATeachers(spreadsheetId: string): Promise<SBATeacher[]> {
    return GetSBATeachers(spreadsheetId)
  }

  export async function removeSBATeacher(spreadsheetId: string, teacherEmail: string): Promise<void> {
    await RemoveSBATeacher(spreadsheetId, teacherEmail)
  }


  export async function fetchTeacherAssignments(): Promise<SBATeacherAssignment[]> {
    return (await GetTeacherAssignments()) as SBATeacherAssignment[]
  }


  export async function assignSBAAcademicTeacher(
    spreadsheetId: string,
    assignment: SBATeacherAssignment,
  ): Promise<void> {
    return AssignSBAAcademicTeacher(spreadsheetId, assignment)
  }


  export async function removeSBAAcademicTeacher(
    spreadsheetId: string,
    teacherEmail: string,
    className: string,
    subject: string,
  ): Promise<void> {
    return RemoveSBAAcademicTeacher(
      spreadsheetId,
      teacherEmail,
      className,
      subject,
    )
  }
