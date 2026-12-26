import '../sba/styles/sba-sheet.css'
import  type {ClassResultsResponse} from '../../api/results'





export default function ClassSCoreSheet({
    class: className,
    term,
    academicYear,
    students
}: ClassResultsResponse) {
  // Calculate class statistics from the students returned for this subject.
//   const students = result.students ?? []

//   const boysCount = students.filter(
//     (student) => student.gender?.trim().toLowerCase() === 'male',
//   ).length

//   const girlsCount = students.filter(
//     (student) => student.gender?.trim().toLowerCase() === 'female',
//   ).length

//   const totalStudents = students.length

console.log('ClassSCoreSheet students:', students)
console.log('ClassResultsSheet students results:', students[0].results)

  return (
    <div className="sba-sheet bg-[#feffff] dark:bg-black dark:text-white">
      {/* Sheet heading */}
      <div className="sba-sheet-header">
        <h2>SCHOOL BASED ASSESSMENT AT BASIC EDUCATION LEVEL</h2>
        <h3 className='font-serif'>TERMLY ASSESSMENT SCORE SHEET FOR {className}</h3>
        <h3 className='font-serif'>{academicYear.toUpperCase()}, {term.toUpperCase()}</h3>


      </div>

      {/* Results table */}
      <div className="sba-table-container">
        <table className="sba-table">
          <thead className="font-serif uppercase text-[11px]">
            <tr >
              <th rowSpan={2}>No.</th>
              <th rowSpan={2} className='text-sm font-serif uppercase'>Name of Pupil</th>

              <th colSpan={students[0].results.length}>SUBJECTS</th>

              <th rowSpan={2}>
                Total <br /> (A+B) <br /> 100%
              </th>

              <th rowSpan={2}>
                Ave. <br /> Score <br /> (60)
              </th>

              <th rowSpan={2}>
                Raw <br /> Score
              </th>

              <th rowSpan={2}>
                Aggre.
              </th>

              <th rowSpan={2} className="task-header">Position</th>
            </tr>

            <tr>
                {students[0].results.map((subjectResult, index) => (
                    <th key={index} className="task-header">{subjectResult.subject}</th>
                ))}
              {/* <th className="task-header">Test 1</th>
              <th className="task-header">Group</th>
              <th className="task-header">Test 2</th>
              <th className="task-header">Project</th> */}
            </tr>
          </thead>

          <tbody>
            {students.map((student, index) => (

                    <tr key={index}>
                        <td>{index + 1}</td>
                        <td>{student.fullName}</td>
                        {
                            student.results.map((subjectResult, index) => (
                                <td key={index}>{subjectResult.total}</td>

                            ))
                        }
                        <td>{student.totalScore}</td>
                        <td>{student.averageScore.toFixed(2)}</td>
                        <td>{student.rawScore.toFixed(2)}</td>
                        <td>{student.aggregate}</td>
                        <td>{student.position}</td>

                    </tr>


            ))}
          </tbody>

          {/* <tfoot className='bg-gray-100 dark:bg-neutral-800'>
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
          </tfoot> */}
        </table>
      </div>
    </div>
  )
}
