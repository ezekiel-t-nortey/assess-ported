import type { ClassResultsResponse } from '@/api/results'

export interface ResultSlipSubject {
    subject: string
    classScore: number
    examScore: number
    total: number
    grade: string
    position: string
    remarks: string
  }

  export interface ResultSlipGeneralRemarks {
    attendance: string | number
    conduct: string
    interest: string
    remarks: string
    promoted: string
    vacationDate: string
    reopeningDate: string
    tution: number
    feeding: number
  }

  export interface StudentResultSlip {
    studentId: string
    fullName: string
    gender: string
    _class: string
    term: string
    academicYear: string
    subjects: ResultSlipSubject[]
    totalScore: number
    averageScore: number
    rawScore: number | null
    bestSixGrades: number | null
    bestElectives: string[]
    ranking: string
    generalRemarks: ResultSlipGeneralRemarks
  }




export function transformClassResultsToSlips(classResults: ClassResultsResponse): StudentResultSlip[] {
  return classResults.students.map((student) => {
    // Find this student's general remarks.
    const studentRemark = classResults.remarks.find(
      (remark) =>
        remark.studentId === student.studentId
    )

    return {
      studentId: student.studentId,
      fullName: student.fullName,
      gender: student.gender,

      _class: classResults.class,
      term: classResults.term,
      academicYear: classResults.academicYear,

      // Convert subject results into the format
      // expected by ResultSlipRenderer.
      subjects: student.results.map((result) => ({
        subject: result.subject,
        classScore: result.classScore,
        examScore: result.examScore,
        total: result.total,
        grade: result.grade,
        position: result.position,
        remarks: result.remarks,
      })),

      totalScore: student.totalScore,
      averageScore: student.averageScore,
      rawScore:student.rawScore,
      bestSixGrades: student.aggregate,

      // These fields are not currently supplied
      // by StudentResults, so we do not invent values.
    //   rawScore: null,
    //   bestSixGrades: null,
      bestElectives: [],

      ranking: student.position,

      generalRemarks: {
        attendance: studentRemark?.attendance ?? '',
        conduct: studentRemark?.conduct ?? '',
        interest: studentRemark?.interest ?? '',
        remarks: studentRemark?.remarks ?? '',
        promoted: studentRemark?.promoted ?? '',
        vacationDate: studentRemark?.vacationDate ?? '',
        reopeningDate: studentRemark?.reopeningDate ?? '',
        tution: studentRemark?.tution ?? 0,
        feeding: studentRemark?.feeding ?? 0,
      },
    }
  })
}
