import { useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from '@tanstack/react-router'
import { useReactToPrint } from 'react-to-print'
import {
  ArrowLeft,
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  Loader2,
  Printer,
} from 'lucide-react'

import { Button } from '@/components/ui/button'
import { transformClassResultsToSlips } from '@/utils/resultSlipUtils'

import type { ClassResultsResponse } from '@/api/results'
import { GetResultSlipData } from '../../wailsjs/go/api/AssessAPI'
import type { ResultSlipData } from '@/components/results/ResultSlip'
import ResultSlip from '@/components/results/ResultSlip'
import { GetSchoolLogoDataURL } from '../../wailsjs/go/main/App'

// import ClassicResultSlip from '@/components/results/ClassicResultSlip'

export default function ResultSlipsPage() {
  const navigate = useNavigate()


  const printRef = useRef<HTMLDivElement>(null)
  const printAllRef = useRef<HTMLDivElement>(null)

  const [search, setSearch] = useState('')
  const [currentIndex, setCurrentIndex] = useState(0)

  const [slipData, setSlipData] = useState<ResultSlipData | null>(null)
  const [loadingData, setLoadingData] = useState(true)
  const [dataError, setDataError] = useState('')

  // Load school information.
  useEffect(() => {
    let cancelled = false

    async function loadSlipData() {
      try {
        setLoadingData(true)
        setDataError('')

        const data = await GetResultSlipData()

        if (!cancelled) {
          const preview = await GetSchoolLogoDataURL(data.school.logoPath)
          data.school.logoPath = preview
          setSlipData(data as ResultSlipData)

        }
      } catch (error) {
        if (!cancelled) {
          setDataError(
            error instanceof Error
              ? error.message
              : 'Failed to load school information.'
          )
        }
      } finally {
        if (!cancelled) {
          setLoadingData(false)
        }
      }
    }

    loadSlipData()

    return () => {
      cancelled = true
    }
  }, [])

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

  // Transform class results into individual student slips.
  const slips = useMemo(
    () =>
      classResults
        ? transformClassResultsToSlips(classResults)
        : [],
    [classResults]
  )

  // Search students.
  const filteredSlips = useMemo(() => {
    return slips.filter((slip) =>
      slip.fullName.toLowerCase().includes(search.toLowerCase())
    )
  }, [slips, search])

  const currentSlip = filteredSlips[currentIndex]

  // Navigation commands.
  const handleSearch = (value: string) => {
    setSearch(value)
    setCurrentIndex(0)
  }

  const handleFirst = () => {
    setCurrentIndex(0)
  }

  const handlePrevious = () => {
    setCurrentIndex((previous) => Math.max(0, previous - 1))
  }

  const handleNext = () => {
    setCurrentIndex((previous) =>
      Math.min(filteredSlips.length - 1, previous + 1)
    )
  }

  const handleLast = () => {
    setCurrentIndex(Math.max(0, filteredSlips.length - 1))
  }

  // Print the currently selected student slip.
  const handlePrint = useReactToPrint({
    contentRef: printRef,
    documentTitle: currentSlip
      ? `${currentSlip.fullName}-Result-Slip`
      : 'Student-Result-Slip',

    pageStyle: `
      @page {
        size: A4 portrait;

      }

      @media print {
        body {
          -webkit-print-color-adjust: exact !important;
          print-color-adjust: exact !important;
        }
      }
    `,
  })

  // Print all student slips.
  const handlePrintAll = useReactToPrint({
    contentRef: printAllRef,
    documentTitle: `${classResults?.class}-${classResults?.term}-${classResults?.academicYear}-All-Result-Slips`,

    pageStyle: `
      @page {
        size: A4 portrait;
      }

      @media print {
        body {
          -webkit-print-color-adjust: exact !important;
          print-color-adjust: exact !important;
        }
      }
    `,
  })

  // Loading state.
  if (loadingData) {
    return (
      <div className="flex h-48 items-center justify-center">
        <Loader2 className="mr-2 size-5 animate-spin" />
        <span className="text-sm text-muted-foreground">
          Loading school information...
        </span>
      </div>
    )
  }

  // Error state.
  if (dataError || !slipData) {
    return (
      <div className="p-6">
        <h2 className="font-semibold">
          Unable to load result slip data
        </h2>

        <p className="mt-2 text-sm text-destructive">
          {dataError || 'School information is unavailable.'}
        </p>
      </div>
    )
  }

  // No class results.
  if (!classResults) {
    return (
      <div className="p-6">
        <h2 className="text-lg font-semibold">
          No class results available
        </h2>

        <p className="mt-2 text-sm text-muted-foreground">
          Fetch class results before viewing student slips.
        </p>

        <Button
          className="mt-4"
          onClick={() => navigate({ to: '/results' })}
        >
          <ArrowLeft className="mr-2 size-4" />
          Back to Results
        </Button>
      </div>
    )
  }

  return (
    <div className="flex h-full min-h-0 flex-col gap-3">

      {/* Toolbar */}
      <div className="flex flex-wrap items-center gap-2 border-b pb-3">

        {/* Search */}
        <input
          type="search"
          placeholder="Search student..."
          value={search}
          onChange={(event) => handleSearch(event.target.value)}
          className="h-9 w-48 rounded-md border bg-background px-3 text-sm"
        />

        {/* First */}
        <Button
          variant="outline"
          size="icon"
          onClick={handleFirst}
          disabled={currentIndex === 0 || filteredSlips.length === 0}
          title="First student"
          aria-label="First student"
        >
          <ChevronsLeft className="size-4" />
        </Button>

        {/* Previous */}
        <Button
          variant="outline"
          size="icon"
          onClick={handlePrevious}
          disabled={currentIndex === 0 || filteredSlips.length === 0}
          title="Previous student"
          aria-label="Previous student"
        >
          <ChevronLeft className="size-4" />
        </Button>

        {/* Student Counter */}
        <div className="rounded bg-neutral-100 px-3 py-2 text-sm dark:bg-neutral-800">
          {filteredSlips.length > 0
            ? `${currentIndex + 1}/${filteredSlips.length}`
            : 'No records'}
        </div>

        {/* Next */}
        <Button
          variant="outline"
          size="icon"
          onClick={handleNext}
          disabled={
            currentIndex >= filteredSlips.length - 1 ||
            filteredSlips.length === 0
          }
          title="Next student"
          aria-label="Next student"
        >
          <ChevronRight className="size-4" />
        </Button>

        {/* Last */}
        <Button
          variant="outline"
          size="icon"
          onClick={handleLast}
          disabled={
            currentIndex >= filteredSlips.length - 1 ||
            filteredSlips.length === 0
          }
          title="Last student"
          aria-label="Last student"
        >
          <ChevronsRight className="size-4" />
        </Button>

        {/* Print */}
        <Button
          variant="outline"
          // size="icon"
          onClick={() => handlePrint()}
          disabled={!currentSlip}
          title="Print result slip"
          aria-label="Print result slip"
        >
          {/* <Printer className="size-4" /> */}
          <Printer className="mr-2 size-4" />
          Print 1
        </Button>

        {/* Print All */}
        <Button
          variant="outline"
          // onClick={() => handlePrintAll()}
          onClick={() => {
            console.log('Print all ref:', printAllRef.current)
            console.log('Number of slips:', slips.length)
            handlePrintAll()
          }}
          disabled={slips.length === 0}
          title="Print all student slips"
        >
          <Printer className="mr-2 size-4" />
          Print All ({slips.length})
        </Button>

        {/* Back to Results */}
        <Button
          variant="outline"
          size="icon"
          onClick={() => navigate({ to: '/results' })}
          title="Back to Results"
          aria-label="Back to Results"
        >
          <ArrowLeft className="size-4" />
        </Button>
      </div>

      {/* Result Slip */}
      <div className="min-h-0 flex-1 overflow-auto">

        {currentSlip ? (
          <div ref={printRef}>
            <ResultSlip
              result={currentSlip}
              data={slipData}
              numberOnRoll={slips.length}
            />
          </div>
        ) : (
          <div className="flex h-48 items-center justify-center">
            <p className="text-sm text-muted-foreground">
              No students found matching "{search}".
            </p>
          </div>
        )}

        {/* All Student Slips - Print Container */}
        <div ref={printAllRef} className="all-slips-print">
          {slips.map((slip) => (
            <div
              key={slip.studentId}
              className="student-slip-print"
            >
              <ResultSlip
                result={slip}
                data={slipData}
                numberOnRoll={slips.length}
              />
            </div>
          ))}
        </div>

      </div>
    </div>
  )
}
