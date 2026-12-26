import { GetClassResults} from "../../wailsjs/go/api/AssessAPI"


export interface ResultFilters {
    Term: string
    AcademicYear: string
    Class: string
}

export interface ClassSubjectResult {
studentId: string
fullName: string
gender: string
subject: string
_class: string
term: string
academicYear: string
test1: number
groupWork: number
test2: number
project: number
subTotal: number
classScore: number
exam: number
examScore: number
total: number
grade: string
position: string
remarks: string
}

export interface ClassResultStudent {
studentId: string
fullName: string
gender: string
totalScore: number
averageScore: number
rawScore: number
aggregate: number
position: string
results: ClassSubjectResult[]
}

export interface StudentTermResults{
    class: string;
    term: string;
    academicYear: string;
    results: ClassSubjectResult[];
    remark?: StudentRemark;
}

export interface ClassResultsResponse {
class: string
term: string
academicYear: string
students: ClassResultStudent[]
remarks: StudentRemark[]
}

export interface StudentRemark {
studentId: string
fullName: string
_class: string
year: string
term: string
vacationDate: string
reopeningDate: string
conduct: string
interest: string
attendance: string
remarks: string
promoted: string
tution: number
feeding: number
}

export async function fetchClassResults(filters: ResultFilters): Promise<ClassResultsResponse> {
    return (await GetClassResults(filters)) as ClassResultsResponse
}


// export async function fetchStudentResults(studentId: string, filters: ResultFilters): Promise<ClassSubjectResult[]> {
//     return (await GetStudentResults(studentId)) as StudentTermResults[]
// }
