import './styles/sba-sheet.css'

interface SBAIndividualResult {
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

interface SBASubjectResult {
  classAverage: number
  boysAverage: number
  girlsAverage: number
  students: SBAIndividualResult[]
}

interface SBASubjectSheetProps {
  className: string
  term: string
  academicYear: string
  subject: string
  teacherName: string
  result: SBASubjectResult
}

export default function SBASubjectSheet({
  className,
  term,
  academicYear,
  subject,
  teacherName,
  result,
}: SBASubjectSheetProps) {
  // Calculate class statistics from the students returned for this subject.
  const students = result.students ?? []

  const boysCount = students.filter(
    (student) => student.gender?.trim().toLowerCase() === 'male',
  ).length

  const girlsCount = students.filter(
    (student) => student.gender?.trim().toLowerCase() === 'female',
  ).length

  const totalStudents = students.length

  return (
    <div className="sba-sheet bg-[#feffff] dark:bg-black dark:text-white">
      {/* Sheet heading */}
      <div className="sba-sheet-header">
        <h2>SCHOOL BASED ASSESSMENT AT BASIC EDUCATION LEVEL</h2>
        <h3 className='font-serif'>TERMLY ASSESSMENT RECORDING SHEET</h3>

        {/* First metadata row */}
        <div className="sba-sheet-details">
          <span className='uppercase font-serif'>
            <strong>SUBJECT:</strong> {subject}
          </span>

          <span className='uppercase font-sans'>
            <strong>CLASS:</strong> {className}
          </span>

          <span className='uppercase font-sans'>
            <strong>TERM:</strong> {term}
          </span>

          <span className='uppercase font-sans'>
            <strong>YEAR:</strong> {academicYear}
          </span>
        </div>

        {/* Second metadata row */}
        <div className="sba-sheet-roll-details">
          {/* <span>
            <strong>TEACHER:</strong>
            <span className="sba-blank-field"></span>
          </span> */}
          <span className='uppercase font-serif'>
            <strong>TEACHER:</strong>{' '}
            {teacherName || '________________________'}
          </span>

          <span className='uppercase font-sans'>
            <strong>NO. ON ROLL:</strong> {totalStudents}
          </span>

          <span className='uppercase font-sans'>
            <strong>BOYS:</strong> {boysCount}
          </span>

          <span className='uppercase font-sans'>
            <strong>GIRLS:</strong> {girlsCount}
          </span>
        </div>
      </div>

      {/* Results table */}
      <div className="sba-table-container">
        <table className="sba-table">
          <thead className="font-serif uppercase text-[11px]">
            <tr >
              <th rowSpan={2}>No.</th>
              <th rowSpan={2} className='text-sm font-serif uppercase'>Name of Pupil</th>

              <th colSpan={4}>TASKS</th>

              <th rowSpan={2}>
                Sub <br /> Total <br /> (60)
              </th>

              <th rowSpan={2}>
                (A) <br /> 50%
              </th>

              <th rowSpan={2}>
                Term <br /> Exams <br /> (100)
              </th>

              <th rowSpan={2}>
                (B) <br /> 50%
              </th>

              <th rowSpan={2}>
                Total <br /> (A+B) <br /> 100%
              </th>

              <th rowSpan={2} className="task-header">Position</th>
            </tr>

            <tr>
              <th className="task-header">Test 1</th>
              <th className="task-header">Group</th>
              <th className="task-header">Test 2</th>
              <th className="task-header">Project</th>
            </tr>
          </thead>

          <tbody>
            {students.map((student, index) => (
              <tr key={student.studentId}>
                <td className='font-serif'>{index + 1}</td>
                <td className="sba-student-name">{student.fullName}</td>
                <td>{student.test1}</td>
                <td>{student.groupWork}</td>
                <td>{student.test2}</td>
                <td>{student.project}</td>
                <td>{student.subTotal}</td>
                <td>{student.classScore}</td>
                <td>{student.exam}</td>
                <td>{student.examScore}</td>
                <td>{student.totalScore}</td>
                <td>{student.position}</td>
              </tr>
            ))}
          </tbody>

          <tfoot className='bg-gray-100 dark:bg-neutral-800'>
            <tr>
              <td colSpan={2} className='font-serif uppercase'>Boys' Average</td>
              <td

                colSpan={10}
                style={{ textAlign: 'right', paddingRight: '7px' }}
              >
                {result.boysAverage.toFixed(2)}
              </td>
            </tr>

            <tr>
              <td colSpan={2} className='font-serif uppercase'>Girls' Average</td>
              <td
                colSpan={10}
                style={{
                  textAlign: 'right',
                  paddingRight: '7px',
                  color: 'blue',
                }}
              >
                {result.girlsAverage.toFixed(2)}
              </td>
            </tr>

            <tr>
              <td colSpan={2} className='font-serif uppercase'>Overall Average</td>
              <td
                colSpan={10}
                style={{
                  textAlign: 'right',
                  paddingRight: '7px',
                  color: 'darkred',
                }}
              >
                {result.classAverage.toFixed(2)}
              </td>
            </tr>
          </tfoot>
        </table>
      </div>
    </div>
  )
}
