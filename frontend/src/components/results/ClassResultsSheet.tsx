import type { ClassResultsResponse } from '../../api/results'
// interface ClassResultStudent {
//     studentId: string
//     fullName: string
//     gender: string
//     totalScore: number
//     averageScore: number
//     rawScore: number
//     aggregate: number
//     position: string
//   }

  // interface ClassResultsSheetProps {
  //   className: string
  //   term: string
  //   academicYear: string
  //   students: ClassResultStudent[]
  // }



  export default function ClassResultsSheet({
    class:className,
    term,
    academicYear,
    students,
  }: ClassResultsResponse) {
    // const boysCount = students.filter(
    //   (student) => student.gender?.trim().toLowerCase() === 'male',
    // ).length

    // const girlsCount = students.filter(
    //   (student) => student.gender?.trim().toLowerCase() === 'female',
    // ).length
  // console.log('ClassResultsSheet students results:', students[0].results)
    return (
      <div className="results-sheet dark:text-neutral-300">

        {/* Sheet heading */}
        <div className="results-sheet-header">
          <h2>
            SCHOOL BASED ASSESSMENT AT BASIC EDUCATION LEVEL
          </h2>

          <h3>
            TERMLY ACADEMIC RESULTS SUMMARY FOR {className.toUpperCase()} <br /> {term.toUpperCase()}, {academicYear}
          </h3>
          <h3></h3>

          {/* First metadata row */}
          {/* <div className="results-sheet-details">
            <span>
              <strong>CLASS:</strong> {className}
            </span>

            <span>
              <strong>TERM:</strong> {term}
            </span>

            <span>
              <strong>YEAR:</strong> {academicYear}
            </span>
          </div> */}

          {/* Second metadata row */}
          {/* <div className="results-sheet-roll-details">
            <span>
              <strong>NO. ON ROLL:</strong> {students.length}
            </span>

            <span>
              <strong>BOYS:</strong> {boysCount}
            </span>

            <span>
              <strong>GIRLS:</strong> {girlsCount}
            </span>
          </div> */}
        </div>

        {/* Results table */}
        <div className="results-table-container">
          <table className="results-table">
            <thead>
              <tr>
                <th>No.</th>
                <th>Student ID</th>
                <th className="results-student-name">
                  Full Name
                </th>
                <th>Total Score</th>
                <th>Average</th>
                <th>Raw Score</th>
                <th>Aggregate</th>
                <th>Position</th>
              </tr>
            </thead>

            <tbody>
              {students.map((student, index) => (
                <tr key={student.studentId}>
                  <td>{index + 1}</td>

                  <td>{student.studentId}</td>

                  <td className="results-student-name">
                    {student.fullName}
                  </td>


                  <td>{student.totalScore.toFixed(2)}</td>

                  <td>{student.averageScore.toFixed(2)}</td>

                  <td>{student.rawScore.toFixed(2)}</td>

                  <td>{student.aggregate}</td>

                  <td>{student.position}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

      </div>
    )
  }
