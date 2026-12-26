import type { StudentResultSlip } from '@/utils/resultSlipUtils'
import "./styles/slip-sheet.css"
import defaultLogo from '../../assets/images/logo5.png'

export interface ResultSlipData {
  school: {
    name: string
    address: string
    logoPath: string
    email: string
    primaryPhone: string
    secondaryPhone: string
  }
  settings: {
    totalAttendance: number
    vacationDate: string
    nextTermBegins: string
    tuition: number
    feeding: number
  }
}

interface ResultSlipProps {
  result: StudentResultSlip
  data: ResultSlipData
  numberOnRoll: number
}

function formatDate(value?: string) {
  if (!value) return ''

  const date = new Date(value)

  if (Number.isNaN(date.getTime())) return value

  return new Intl.DateTimeFormat('en-GB', {
    dateStyle: 'full',
  }).format(date)
}

function formatScore(value?: number) {
  return value && value > 0 ? value.toFixed(2) : ''
}

export default function ResultSlip({
  result,
  data,
  numberOnRoll,
}: ResultSlipProps) {
  const school = data?.school
  const termSettings = data?.settings

  const schoolLogo = school?.logoPath || defaultLogo

  const hideElectives =
    result?._class?.toLowerCase().includes('kg') ||
    result?._class?.toLowerCase().includes('nur')

  return (
    <article
      className="result-slip relative m-auto mb-5 w-[80%] font-mono shadow-sm"
      id={`result-${result.studentId}`}
    >
      <div
        className={`slip-content flex h-full w-full flex-col px-4 ${
          hideElectives ? 'gap-3 py-4' : 'py-0'
        }`}
      >
        {/* School Header */}
        <header className="box">
          <img
            src={schoolLogo}
            alt="School logo"
            className="school-logo"
          />

          <h4 className="label label-text font-serif text-[13px]">
            {school?.name?.toUpperCase() || 'SCHOOL NAME'}
          </h4>

          <h5 className="font-sans text-[11px]">
            {school?.address?.toUpperCase()}
          </h5>

          <h5 className="font-sans text-[11px]">
            {school?.primaryPhone}
            {school?.secondaryPhone
              ? `, ${school.secondaryPhone}`
              : ''}
          </h5>

          <h5 className="font-sans text-[11px]">
            {school?.email}
          </h5>

          <h4 className="label label-text mt-1 font-serif">
            STUDENT'S TERMINAL REPORTS
          </h4>
        </header>

        {/* Student and Term Details */}
        <section className="box-grid">
          <div className="box-grid-item">
            <h6 className="label font-serif">Student:</h6>

            <h4 className="label-text font-sans">
              {result.fullName?.toUpperCase()}
            </h4>

            <h6 className="label font-serif">Class:</h6>

            <h4 className="label-text font-sans">
              {result._class?.toUpperCase()}
            </h4>

            <h6 className="label font-serif">
              Number On Roll:
            </h6>

            <h4 className="label-text font-sans">
              {numberOnRoll} STUDENTS
            </h4>
          </div>

          <div className="box-grid-item text-[13px]">
            <h6 className="label font-serif">
              Academic Year/Term:
            </h6>

            <h4 className="label-text font-sans">
              {result.academicYear?.toUpperCase()} /{' '}
              {result.term?.toUpperCase()}
            </h4>

            <h6 className="label font-serif">
              Date Vacated:
            </h6>

            <h4 className="label-text font-sans">
              {formatDate(termSettings?.vacationDate).toUpperCase()}
            </h4>

            <h6 className="label font-serif">
              School Re-opens:
            </h6>

            <h4 className="label-text font-sans">
              {formatDate(termSettings?.nextTermBegins).toUpperCase()}
            </h4>
          </div>
        </section>

        {/* Subject Results */}
        <section className="table-box">
          <table className="w-full text-[13px]">
            <thead>
              <tr className="text-[9px] uppercase">
                <th className="font-serif text-[11px]">
                  Subject
                </th>

                <th className="font-serif">
                  Class Score
                </th>

                <th className="font-serif">
                  Exams Score
                </th>

                <th className="font-serif">
                  Total Score
                </th>

                <th className="font-serif">
                  Grade
                </th>

                <th className="font-serif">
                  Position
                </th>

                <th className="font-serif text-[11px]">
                  Remarks
                </th>
              </tr>
            </thead>

            <tbody>
              {result.subjects?.map((item) => (
                <tr key={item.subject} className="font-sans">
                  <td className="subject">
                    {item.subject}
                  </td>

                  <td>{formatScore(item.classScore)}</td>

                  <td>{formatScore(item.examScore)}</td>

                  <td>{formatScore(item.total)}</td>

                  <td>
                    {item.grade && item.grade !== '0'
                      ? item.grade
                      : ''}
                  </td>

                  <td>{item.position}</td>

                  <td className="left capitalize">
                    {item.remarks}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>

        {/* Academic Indicators */}
        <section className="detail-box">
          <div className="detail-record-box">
            <table className="detail-table">
              <tbody>
                <tr>
                  <th colSpan={2} className="font-serif">
                    Academic Indicators
                  </th>
                </tr>

                <tr>
                  <td>
                    Attendance:{' '}
                    <span>
                      {result.generalRemarks?.attendance} /{' '}
                      {termSettings?.totalAttendance}
                    </span>
                  </td>

                  <td>
                    Total Score:{' '}
                    <span>{result.totalScore}</span>
                  </td>
                </tr>

                <tr>
                  <td>
                    Conduct:{' '}
                    <span>{result.generalRemarks?.conduct}</span>
                  </td>

                  <td>
                    Raw Score:{' '}
                    <span>{result.rawScore}</span>
                  </td>
                </tr>

                <tr>
                  <td>
                    Interest:{' '}
                    <span>{result.generalRemarks?.interest}</span>
                  </td>

                  <td>
                    Average Score:{' '}
                    <span>{result.averageScore}</span>
                  </td>
                </tr>

                <tr>
                  <td>
                    Aggregate:{' '}
                    <span>{result.bestSixGrades}</span>
                  </td>

                  <td>
                    Position in Class:{' '}
                    <span>{result.ranking}</span>
                  </td>
                </tr>

                {result.generalRemarks?.promoted && (
                  <tr>
                    <td colSpan={2}>
                      Promotion:{' '}
                      <span>
                        {result.generalRemarks.promoted}
                      </span>
                    </td>
                  </tr>
                )}

                <tr>
                  <td colSpan={2}>
                    Teachers Remarks:{' '}
                    <span>
                      {result.generalRemarks?.remarks}
                    </span>
                  </td>
                </tr>

                {!hideElectives && (
                  <tr>
                    <td colSpan={2} className="text-right">
                      Best Electives:{' '}
                      {result.bestElectives?.map((subject) => (
                        <span key={subject}>
                          {subject.toUpperCase()}{' '}
                        </span>
                      ))}
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </section>

        {/* QR Code and Headteacher Endorsement */}
        <footer className={hideElectives ? 'base-kg' : 'base'}>
          <div className="qr-box">
            {/* QR code will be connected after porting the
                original useQRCode functionality. */}
          </div>

          <div className="signature-box">
            <p className="mt-5 text-slate-400">
              --------------------
            </p>

            <p className="detail-text font-serif text-sm">
              Head Teacher's Endorsement
            </p>
          </div>
        </footer>
      </div>
    </article>
  )
}
