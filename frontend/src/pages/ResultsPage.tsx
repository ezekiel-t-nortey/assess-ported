import { useMemo, useRef, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useReactToPrint } from 'react-to-print'
import { Loader2, Printer, Search, FileText } from 'lucide-react'

import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'

import { sbaClassesQueryOptions } from '@/queries/sbaQueries'
import { academicYearsQueryOptions } from '@/queries/storeQueries'
import { fetchClassResults } from '@/api/results'
import ClassResultsSheet from '@/components/results/ClassResultsSheet'
// import ClassSCoreSheet from '@/components/results/ClassScoreSheet'
import '@/components/results/styles/results-sheet.css'

import type {
  ClassResultsResponse,
  ResultFilters,
} from '@/api/results'


export default function ResultsPage() {

  const navigate = useNavigate()

   // Retrieve previously fetched class results.
   const storedResults = sessionStorage.getItem('classResults')

   const classResults = useMemo<ClassResultsResponse | null>(() => {
     if (!storedResults) return null

     try {
       return JSON.parse(storedResults) as ClassResultsResponse
     } catch {
       return null
     }
   }, [storedResults])

   console.log('classResults', classResults)

  // Load available classes and academic years.
  const {
    data: classes = [],
    isLoading: loadingClasses,
  } = useQuery(sbaClassesQueryOptions())

  const {
    data: academicYears = [],
    isLoading: loadingAcademicYears,
  } = useQuery(academicYearsQueryOptions())

  // Filter state.
  const [selectedClass, setSelectedClass] = useState(classResults?.class || '')
  const [term, setTerm] = useState(classResults?.term || '')
  const [academicYear, setAcademicYear] = useState('2026/2027')

  // Results state.
  const [results, setResults] =  useState<ClassResultsResponse | null>(classResults || null)

    console.log('results', results)

  const [loadingResults, setLoadingResults] = useState(false)
  const [resultsError, setResultsError] = useState('')

  // Selected students.
  const [selectedStudents, setSelectedStudents] =
    useState<string[]>([])

    console.log('selectedStudents', selectedStudents)

  const printRef = useRef<HTMLDivElement>(null)

  // Fetch class results.
  const handleFetchResults = async () => {
    if (!selectedClass || !term || !academicYear) {
      setResultsError('Please select a class, term and academic year.')
      return
    }

    const filters: ResultFilters = {
      Class: selectedClass,
      Term: term,
      AcademicYear: academicYear,
    }

    setLoadingResults(true)
    setResultsError('')
    setResults(null)
    setSelectedStudents([])

    try {
      const data = await fetchClassResults(filters)
      setResults(data)
    } catch (error) {
      setResultsError(
        error instanceof Error
          ? error.message
          : 'Failed to fetch class results.'
      )
    } finally {
      setLoadingResults(false)
      sessionStorage.setItem('classResults', JSON.stringify(results))
    }
  }


  // Open result slips for the fetched class results.
const handleViewSlips = () => {
  if (!results || results.students.length === 0){
    setResultsError('No results available to view slips.')
    return
  }

  sessionStorage.setItem('classResults', JSON.stringify(results))

  navigate({
    to: '/results/slips',
  })
}

  // Print results.
  const handlePrint = useReactToPrint({
    contentRef: printRef,
    // documentTitle: `${selectedClass}-${term}-${academicYear}-Results`,
  })


  return (
    <div className="flex h-full min-h-0 flex-col gap-2">

      {/* Toolbar */}
      <div className="flex flex-wrap items-center gap-2 border-b pb-3">

        {/* Class */}
        <Select
          value={selectedClass}
          onValueChange={(value) => setSelectedClass(value ?? '')}
        >
          <SelectTrigger className="w-37.5">
            <SelectValue placeholder="Select class" />
          </SelectTrigger>

          <SelectContent>
            {classes?.map((item) => (
              <SelectItem
                key={item.spreadsheetId}
                value={item.name}
              >
                {item.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        {/* Term */}
        <Select value={term} onValueChange={(value) => setTerm(value ?? '')}>
          <SelectTrigger className="w-35">
            <SelectValue placeholder="Select term" />
          </SelectTrigger>

          <SelectContent>
            <SelectItem value="term 1">Term 1</SelectItem>
            <SelectItem value="term 2">Term 2</SelectItem>
            <SelectItem value="term 3">Term 3</SelectItem>
          </SelectContent>
        </Select>

        {/* Academic Year */}
        <Select
          value={academicYear}
          onValueChange={(value) => setAcademicYear(value ?? '')}
        >
          <SelectTrigger className="w-40">
            <SelectValue placeholder="Academic year" />
          </SelectTrigger>

          <SelectContent>
            {academicYears.map((year) => (
              <SelectItem key={year} value={year}>
                {year}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        {/* Fetch Results */}
        <Button
          onClick={handleFetchResults}
          disabled={
            loadingResults ||
            loadingClasses ||
            loadingAcademicYears
          }
        >
          {loadingResults ? (
            <Loader2 className="mr-2 size-4 animate-spin" />
          ) : (
            <Search className="mr-2 size-4" />
          )}

          {loadingResults ? 'Fetching...' : ''}
        </Button>
        {/* View Slips */}
        {
            results && <Button
            variant="outline"
            size="icon"
            onClick={handleViewSlips}
            disabled={!results || results.students.length === 0}
            title='View result slips'
          >
            <FileText className="size-4" />
          </Button>
        }


        {/* Print */}
          {results&& <Button
            variant="outline"
            size="icon"
            onClick={() => handlePrint()}
            disabled={!results || results.students.length === 0}
            title="Print results"
          >
            <Printer className="size-4" />
          </Button>
        }
      </div>

      {/* Results Content */}
      <div className="flex-1 min-h-0 overflow-auto">

        {/* Loading */}
        {loadingResults && (
          <div className="flex h-48 items-center justify-center">
            <Loader2 className="mr-2 size-5 animate-spin" />
            <span className="text-sm text-muted-foreground">
              Fetching class results...
            </span>
          </div>
        )}

        {/* Error */}
        {!loadingResults && resultsError && (
          <div className="flex h-48 items-center justify-center">
            <p className="text-sm text-destructive">
              {resultsError}
            </p>
          </div>
        )}

        {/* Initial State */}
        {!loadingResults && !results && !resultsError && (
          <div className="flex h-64 flex-col items-center justify-center text-center">
            <Search className="mb-3 size-10 text-muted-foreground" />

            <h3 className="font-medium">
              View Class Results
            </h3>

            <p className="mt-1 text-sm text-muted-foreground">
              Select a class, term and academic year to fetch results.
            </p>
          </div>
        )}

        {/* Empty Results */}
        {!loadingResults &&
          results &&
          results.students.length === 0 && (
            <div className="flex h-48 items-center justify-center">
              <p className="text-sm text-muted-foreground">
                No results found for the selected period.
              </p>
            </div>
          )}

        {/* Results Table */}
        {!loadingResults &&
          results &&
          results.students.length > 0 && (
            // <div ref={printRef} className="space-y-4">

            //   {/* Print Header */}
            //   <div className="hidden print:block text-center">
            //     <h2 className="text-xl font-bold">
            //       {results.class} â€” Academic Results
            //     </h2>

            //     <p>
            //       {results.term} | {results.academicYear}
            //     </p>
            //   </div>

            //   <div className="flex items-center justify-between">
            //     <div>
            //       <h2 className="font-semibold">
            //         {results.class} Results
            //       </h2>

            //       <p className="text-sm text-muted-foreground">
            //         {results.term} Â· {results.academicYear} Â·{' '}
            //         {results.students.length} students
            //       </p>
            //     </div>

            //     <p className="text-sm text-muted-foreground">
            //       {selectedStudents.length} selected
            //     </p>
            //   </div>

            //   <div className="overflow-x-auto rounded-md border">
            //     <table className="w-full text-sm">

            //       <thead className="bg-muted">
            //         <tr>
            //           <th className="w-10 px-3 py-3 text-left print:hidden">
            //             <input
            //               type="checkbox"
            //               checked={allStudentsSelected}
            //               onChange={handleSelectAll}
            //               aria-label="Select all students"
            //             />
            //           </th>

            //           <th className="px-3 py-3 text-left">#</th>
            //           <th className="px-3 py-3 text-left">Student ID</th>
            //           <th className="px-3 py-3 text-left">Full Name</th>
            //           <th className="px-3 py-3 text-right">Total Score</th>
            //           <th className="px-3 py-3 text-right">Average</th>
            //           <th className="px-3 py-3 text-center">Aggregate</th>
            //           <th className="px-3 py-3 text-center">Position</th>
            //           <th className="px-3 py-3 text-center print:hidden">
            //             Action
            //           </th>
            //         </tr>
            //       </thead>

            //       <tbody>
            //         {results.students.map((student, index) => (
            //           <tr
            //             key={student.studentId}
            //             className="border-t hover:bg-muted/50"
            //           >
            //             <td className="px-3 py-3 print:hidden">
            //               <input
            //                 type="checkbox"
            //                 checked={selectedStudents.includes(
            //                   student.studentId
            //                 )}
            //                 onChange={() =>
            //                   handleStudentSelection(student.studentId)
            //                 }
            //                 aria-label={`Select ${student.fullName}`}
            //               />
            //             </td>

            //             <td className="px-3 py-3">
            //               {index + 1}
            //             </td>

            //             <td className="px-3 py-3">
            //               {student.studentId}
            //             </td>

            //             <td className="px-3 py-3 font-medium">
            //               {student.fullName}
            //             </td>

            //             <td className="px-3 py-3 text-right">
            //               {student.totalScore.toFixed(2)}
            //             </td>

            //             <td className="px-3 py-3 text-right">
            //               {student.averageScore.toFixed(2)}
            //             </td>

            //             <td className="px-3 py-3 text-center">
            //               {student.aggregate}
            //             </td>

            //             <td className="px-3 py-3 text-center">
            //               {student.position}
            //             </td>

            //             <td className="px-3 py-3 text-center print:hidden">
            //               <Button
            //                 variant="ghost"
            //                 size="sm"
            //                 onClick={() =>
            //                   handleViewStudentResults(student.studentId)
            //                 }
            //               >
            //                 Results
            //               </Button>
            //             </td>
            //           </tr>
            //         ))}
            //       </tbody>

            //     </table>
            //   </div>
            // </div>
            <div ref={printRef}>
            <ClassResultsSheet
              // schoolName="Demo Academy"
              class={results.class}
              term={results.term}
              academicYear={results.academicYear}
              students={results.students}
              remarks={results.remarks}
            />
          </div>
          )}
      </div>
    </div>
  )
}
