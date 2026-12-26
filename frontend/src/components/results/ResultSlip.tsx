import type { StudentResultSlip } from '@/utils/resultSlipUtils'
import "./styles/slip-sheet.css"
import logo from "../../assets/images/logo.jpg"
import "./styles/classic-slip.css"
import { useQRCode } from '@/hooks/useQRCode'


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

function formatDate(value: string) {
  if (!value) return ''

  const date = new Date(value)

  if (Number.isNaN(date.getTime())) return value

  return new Intl.DateTimeFormat('en-GB', {
    dateStyle: 'long',
  }).format(date)
}




export default function ResultSlip({result,data, numberOnRoll}: ResultSlipProps) {
  const school = data?.school
  school.logoPath = school?.logoPath || logo
  const termSettings = data?.settings
  const { qr, loading, error } = useQRCode(result)




  // Student bill calculations
  const tuition = Number(termSettings?.tuition) || 0
  const feeding = Number(termSettings?.feeding) || 0

  const subTotal = tuition + feeding

  const tuitionArrears = Number(result?.generalRemarks?.tution) || 0
  const feedingArrears = Number(result?.generalRemarks?.feeding) || 0

  const grandTotal =
    subTotal + tuitionArrears + feedingArrears

  // Original KG/Nursery layout condition
  const hideElectives =
    result?._class?.includes('KG 1') ||
    result?._class?.includes('Nur') ||
    result?._class?.includes('NUR')

  return (
    <article
      className="w-[80%] relative mb-5 font-mono shadow-sm m-auto"
      id={`result-${result.studentId}`}
    >
      <div
        className={`relative slip flex h-full w-full flex-col rounded border px-4 dark:border-neutral-800 ${
          hideElectives ? 'gap-5 py-4' : 'py-0'
        }`}
      >
        {/* School Header */}
        <div className="box mt-4">
          {school?.logoPath   && (
            <img
              src={school.logoPath}
              alt="School logo"
              style={{
                width: '80x',
                height: '80px',
                objectFit: 'contain',
              }}
            />
          )}

          <h4 className="label label-text font-serif text-[13px] dark:text-slate-300">
            {school?.name?.toUpperCase() || "DEMO SCHOOL"}
          </h4>

          <h5 className="font-sans text-[11px] dark:text-slate-300">
            {school?.address || "123 Demo Street, Demo City, Country"}
          </h5>

          <h5 className="font-sans text-[11px] dark:text-slate-300">
            {school?.primaryPhone || "+2334567890"}, {school?.secondaryPhone || "+2330987654"}
          </h5>

          <h5 className="font-sans text-[11px] dark:text-slate-300">
            {school?.email}
          </h5>

          <h4 className="label label-text font-serif dark:text-slate-300">
            STUDENT'S TERMINAL REPORTS
          </h4>
        </div>

        {/* Class and Term Details */}
        <div className="box-grid font-mono dark:border-b dark:border-red-950 dark:text-slate-300">
          <div className="box-grid-item text-left">
            <h6 className="label font-serif">Student:</h6>

            <h4 className="font-sans text-md uppercase">
              {result.studentId}-{result.fullName}
            </h4>

            <h6 className="label font-serif">Class:</h6>

            <h4 className="label-text font-sans">
              {result._class}
            </h4>

            <h6 className="label font-serif">Number On Roll:</h6>

            <h4 className="label-text font-sans">
              {numberOnRoll} Students(S)
            </h4>
          </div>

          <div className="box-grid-item text-left text-[13px]">
            <h6 className="label font-serif">
              Academic Year/Term:
            </h6>

            <h4 className="label-text font-sans dark:text-white">
              {result.academicYear}/{result.term}
            </h4>

            <h6 className="label font-serif">
              Date Vacated:
            </h6>

            <h4 className="label-text font-sans">
              {formatDate(termSettings?.vacationDate)}
            </h4>

            <h6 className="label font-serif">
              School Re-opens:
            </h6>

            <h4 className="label-text font-sans">
              {formatDate(termSettings?.nextTermBegins)}
            </h4>
          </div>
        </div>

        {/* Subject Results */}
        <div className="table-box dark:border-neutral-900">
          <table className="w-full text-[13px]">
            <tbody className="font-mono">
              <tr className="text-[9px] uppercase dark:text-slate-300">
                <th className="w-75 border-slate-100 font-serif text-[11px] dark:border-neutral-900">
                  Subject
                </th>

                <th className="h-auto w-4 border-slate-100 font-serif">
                  Class Score
                </th>

                <th className="h-auto w-4 border-slate-100 font-serif">
                  Exams Score
                </th>

                <th className="w-4 border-slate-100 font-serif dark:border-neutral-900">
                  Total Score
                </th>

                <th className="w-4 border-slate-100 font-serif dark:border-neutral-900">
                  Grade
                </th>

                <th className="w-6 border-slate-100 font-serif dark:border-neutral-900">
                  Position
                </th>

                <th className="w-62.5 border-slate-100 font-serif text-[11px] dark:border-neutral-900">
                  Remarks
                </th>
              </tr>

              {result?.subjects?.map((item) => (
                <tr
                  key={item.subject}
                  className="font-sans dark:text-slate-300"
                >
                  <td className="subject border-slate-100 uppercase tracking-widest dark:border-neutral-900">
                    {item.subject}
                  </td>

                  <td className="border-slate-100 dark:border-neutral-900">
                    {item.classScore > 0
                      ? item.classScore.toFixed(2)
                      : ''}
                  </td>

                  <td className="border-slate-100 dark:border-neutral-900">
                    {item.examScore > 0
                      ? item.examScore.toFixed(2)
                      : ''}
                  </td>

                  <td className="border-slate-100 dark:border-neutral-900">
                    {item.total > 0
                      ? item.total.toFixed(2)
                      : ''}
                  </td>

                  <td className="border-slate-100 dark:border-neutral-900">
                    {item.grade && item.grade !== '0'
                      ? item.grade
                      : ''}
                  </td>

                  <td className="border-slate-100 dark:border-neutral-900">
                    {item.position}
                  </td>

                  <td className="left border-slate-100 capitalize dark:border-neutral-900">
                    {item.remarks}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

         {/* Academic Indicators */}
         {/* <section className="detail-box "> */}
          <div className="detail-record-box">
            <table className="detail-table text-sm">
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
                      {result.generalRemarks?.attendance}<span className='lowercase'> out of</span>{' '}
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
        {/* </section> */}

        {/* Headteacher Endorsement */}
        {/* <div className={hideElectives ? 'base-kg' : 'base'}>
          <div className="signature-box">
            <p className="mt-5 text-slate-400">
              --------------------
            </p>

            <p className="detail-text font-serif text-sm font-bold dark:text-slate-400">
              Head Teacher's Endorsement
            </p>
          </div>
        </div> */}
        {/* Page 1 Footer: QR Code and Headteacher Endorsement */}
        <div className="slip-footer">
          <div className="qr-box">
            {qr && (
              <img
                src={qr}
                alt="Student Result QR Code"
                style={{
                  width: '80px',
                  height: '80px',
                  objectFit: 'contain',
                  imageRendering: 'pixelated',
                }}
              />
            )}

            {loading && <span>Generating QR...</span>}

            {error && (
              <span className="text-xs text-red-500">
                QR generation failed
              </span>
            )}
          </div>

          <div className="signature-box">
            <p className="mt-5 text-slate-400">
              --------------------
            </p>

            <p className="detail-text font-serif text-sm font-bold dark:text-slate-400">
              Head Teacher's Endorsement
            </p>
          </div>
        </div>

        {/* Page 2: Student Bill */}
        <div className="student-bill-page">
          <div className="student-bill-content">
            <table className="dark:text-neutral-500">
              <tbody className="font-serif text-sm">
                <tr>
                  <th colSpan={2}>Student Bill</th>
                </tr>

                <tr>
                  <td className="uppercase">Item</td>
                  <td className="uppercase">Amount</td>
                </tr>

                <tr>
                  <td>Tuition fee</td>
                  <td className="font-sans">
                    GHC {tuition}.00
                  </td>
                </tr>

                <tr>
                  <td>Feeding fee</td>
                  <td className="font-sans">
                    GHC {feeding}.00
                  </td>
                </tr>

                <tr>
                  <td className="font-bold">Term Total(A)</td>
                  <td className="font-sans font-bold text-blue-900">
                    GHC {subTotal}.00
                  </td>
                </tr>

                <tr>
                  <td>Arreas (Tuition)</td>
                  <td className="font-sans font-bold">
                    {tuitionArrears > 0
                      ? `GHC ${tuitionArrears}.00`
                      : '--'}
                  </td>
                </tr>

                <tr>
                  <td>Arreas (Feeding)</td>
                  <td className="font-sans">
                    {feedingArrears > 0
                      ? `GHC ${feedingArrears}.00`
                      : '--'}
                  </td>
                </tr>

                <tr>
                  <td className="font-bold">Arrears Total(B)</td>
                  <td className="font-sans font-bold text-blue-900">
                  {tuitionArrears > 0 || feedingArrears > 0
                      ? `GHC ${tuitionArrears + feedingArrears }.00`
                      : '--'}
                  </td>

                </tr>

                <tr>
                  <td className="font-bold italic">Grand Total(A+B)</td>
                  <td
                    className="font-sans"
                    style={{ fontWeight: 500, color: 'red' }}
                  >
                    GHC {grandTotal}.00
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>



      </div>
    </article>
  )
}

