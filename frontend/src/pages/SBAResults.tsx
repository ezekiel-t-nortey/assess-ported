import { useEffect, useState, useRef } from 'react'
import { useReactToPrint } from 'react-to-print'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Printer, Search } from 'lucide-react'
import { useParams } from '@tanstack/react-router'
import { useQuery } from '@tanstack/react-query'
import { academicYearsQueryOptions } from '@/queries/storeQueries'
import SBASubjectSheet from '@/components/sba/SBASubjectSheet'
import { fetchSBAResults, type SBAResultsResponse } from '@/api/sba'
import SBASheetSkeleton from "@/components/sba/SBASheetSkeleton"
import { sbaTeacherAssignmentsQueryOptions } from '@/queries/sbaQueries'

export default function SBAResults() {
  const { className } = useParams({
    from: '/sba/$className/results',
    strict: true,
  })

  const {
    data: academicYears = [],
    isLoading: loadingAcademicYears,
    isError: academicYearsError,
  } = useQuery(academicYearsQueryOptions())

  const {
    data: academicTeacherAssignments = [],
    // isLoading: loadingTeacherAssignments,
  } = useQuery(sbaTeacherAssignmentsQueryOptions())


    const [results, setResults] = useState<SBAResultsResponse | null>(null)
    const [loadingResults, setLoadingResults] = useState(false)
    const [resultsError, setResultsError] = useState('')

    const [term, setTerm] = useState('')
    const [academicYear, setAcademicYear] = useState('2026/2027')
    const printRef = useRef<HTMLDivElement>(null)
    // const [searched, setSearched] = useState(false)

    useEffect(() => {
      console.log('SBA class:', className)
      console.log('Academic teacher assignments:', academicTeacherAssignments)
    }, [className, academicTeacherAssignments])


    const handleSearch = async () => {
        if (!term || !academicYear) return
        console.log(`Fetching SBA results for ${className}, ${term}, ${academicYear}`)

        setLoadingResults(true)
        setResultsError('')
        setResults(null)

        try {
          const data = await fetchSBAResults(
            className,
            term,
            academicYear,
          )

          setResults(data)
        } catch (error) {
          console.error( error)
          const errmsg = error instanceof Error ? error.message : 'Could not fetch SBA results.'
          setResultsError(errmsg.toUpperCase())
        } finally {
          setLoadingResults(false)
        }
    }

    const handlePrint = useReactToPrint({
      contentRef: printRef,
      documentTitle: `SBA-${className}-${term}-${academicYear}`,
    })


  useEffect(() => {
    if (academicYears.length === 0 || academicYear) return

    setAcademicYear(academicYears[academicYears.length - 1])
  }, [academicYears, academicYear])

  console.log(results)

  return (
    <div className="flex h-full min-h-0 flex-col gap-2">

      {/* Toolbar */}
      <div className="flex flex-wrap items-center justify-between gap-1 border-b pb-1">

        {/* Class title */}
        <div>
          <h5 className="text-lg font-semibold tracking-tight">
            {className}
          </h5>

          {/* <p className="text-sm text-muted-foreground">
            School Based Assessment
          </p> */}
        </div>

        {/* Toolbar actions and filters */}
        <div className="flex flex-wrap items-center gap-2">

          {/* Print */}
          <Button
            variant="outline"
            size="icon"
            onClick={handlePrint}
            title="Print results"
            disabled={!results || loadingResults || !!resultsError}
          >
            <Printer className="size-4" />
          </Button>

          {/* Term */}
          <Select
            value={term}
            onValueChange={(value) => setTerm(value ?? '')}
          >
            <SelectTrigger className="w-32.5">
              <SelectValue placeholder="Select term" />
            </SelectTrigger>

            <SelectContent>
              <SelectItem value="term 1">Term 1</SelectItem>
              <SelectItem value="term 2">Term 2</SelectItem>
              <SelectItem value="term 3">Term 3</SelectItem>
            </SelectContent>
          </Select>

          {/* Academic year */}
          <Select
                value={academicYear}
                onValueChange={(value) => setAcademicYear(value ?? '')}
                >
                <SelectTrigger className="w-40">
                    <SelectValue
                    placeholder={
                        loadingAcademicYears
                        ? 'Loading years...'
                        : 'Academic year'
                    }
                    />
                </SelectTrigger>

                <SelectContent>
                    {academicYears.map((year) => (
                    <SelectItem key={year} value={year}>
                        {year}
                    </SelectItem>
                    ))}
                </SelectContent>
            </Select>

          {/* Fetch */}
          <Button
            onClick={handleSearch}
            disabled={!term || !academicYear || loadingResults}
          >
            <Search className="mr-2 size-4" />
            Fetch
          </Button>
        </div>
      </div>
        {academicYearsError && (
        <p className="text-sm text-destructive">
            Failed to load academic years.
        </p>
        )}

      {/* Results area */}

        {/* <div className="flex-1 min-h-0 overflow-y-auto overflow-x-auto">
        {!results && !loadingResults && !resultsError && (
            <div className="flex min-h-75 items-center justify-center">
            <p className="text-muted-foreground">
                Select a term and academic year, then click Fetch.
            </p>
            </div>
        )}


        {loadingResults && (
            <div className="space-y-6">
                {Array.from({ length: 2 }).map((_, index) => (
                <SBASheetSkeleton key={index} />
                ))}
            </div>
        )}

        {resultsError && (
            <div className="flex min-h-75 items-center justify-center">
            <p className="text-destructive">{resultsError}</p>
            </div>
        )}

        {results && !loadingResults && (
            <div className="space-y-6">
            {Object.entries(results.results).map(([subject, result]) => (
                <SBASubjectSheet
                key={subject}
                className={className}
                term={results.term}
                academicYear={results.academicYear}
                subject={subject}
                result={result}
                />
            ))}
            </div>
        )}
        </div> */}

        <div className="flex-1 min-h-0 overflow-y-auto overflow-x-auto">
          <div ref={printRef}>

            {/* Empty state */}
            {!results && !loadingResults && !resultsError && (
              <div className="flex min-h-75 items-center justify-center">
                <p className="text-muted-foreground">
                  Select a term and academic year, then click Fetch.
                </p>
              </div>
            )}

            {/* Loading skeleton */}
            {loadingResults && (
              <div className="space-y-6">
                {Array.from({ length: 2 }).map((_, index) => (
                  <SBASheetSkeleton key={index} />
                ))}
              </div>
            )}

            {/* Error */}
            {resultsError && (
              <div className="flex min-h-75 items-center justify-center">
                <p className="text-destructive lowercase">{resultsError}</p>
              </div>
            )}

            {/* Results */}
            {results && !loadingResults && (
              <div className="space-y-6">
                {Object.entries(results.results).map(([subject, result]) => {
                    if(subject === "English") subject = "English Language"
                  // const classNumber = Number(className.match(/\d+/)?.[0] ?? 0)

                  // const teacherAssignment = academicTeacherAssignments.find(
                  //   (assignment) => {
                  //     const assignmentClass =
                  //       assignment.className.trim().toLowerCase()

                  //     if (assignmentClass !== className.trim().toLowerCase()) {
                  //       return false
                  //     }

                  //     // Basic 1â€“6: class teacher (empty subject)
                  //     if (classNumber >= 1 && classNumber <= 6) {
                  //       return assignment?.subject?.trim() === ''
                  //     }

                  //     // Basic 7â€“9: subject-specific teacher
                  //     return (
                  //       assignment?.subject?.trim().toLowerCase() ===
                  //       subject?.trim().toLowerCase()
                  //     )
                  //   },
                  // )

                  const teacherAssignment = academicTeacherAssignments.find((assignment) => {
                    console.log('Comparing assignment:', {
                      storedClass: assignment.className,
                      currentClass: className,
                      storedSubject: assignment.subject,
                      currentSubject: subject,
                    })

                    const sameClass =
                      assignment.className.trim().toLowerCase() ===
                      className.trim().toLowerCase()

                    if (!sameClass) return false

                    const classNumber = Number(className.match(/\d+/)?.[0] ?? 0)

                    if (classNumber >= 1 && classNumber <= 6) {
                      return !assignment.subject?.trim()
                    }

                    return (
                      assignment.subject?.trim().toLowerCase() ===
                      subject.trim().toLowerCase()
                    )
                  })

                  return (
                    <SBASubjectSheet
                      key={subject}
                      className={className}
                      term={results.term}
                      academicYear={results.academicYear}
                      subject={subject}
                      teacherName={teacherAssignment?.teacherName ?? ''}
                      result={result}
                    />
                  )
                })}
              </div>
            )}

          </div>
        </div>
    </div>
  )
}
