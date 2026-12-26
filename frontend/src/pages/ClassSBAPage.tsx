import { useQuery } from '@tanstack/react-query'
import { useParams, useNavigate } from '@tanstack/react-router'
import {
  ArrowLeft,
  FileSpreadsheet,
  RefreshCw,
  Users,
  BookOpen,
} from 'lucide-react'

import { sbaClassResultsQueryOptions } from '@/queries/sbaQueries'

import { Button } from '@/components/ui/button'

import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'

export default function ClassSBAPage() {
  const navigate = useNavigate()

  const { className } = useParams({
    from: '/sba/$className',
  })

  const {
    data,
    isLoading,
    isError,
    error,
    refetch,
    isFetching,
  } = useQuery(sbaClassResultsQueryOptions(className))

  const handleBack = () => {
    navigate({ to: '/sba' })
  }

  const formatValue = (value: string | number | null | undefined): string | number => {
    if (value === null || value === undefined || value === '') {
      return '-'
    }

    return value
  }

  if (isLoading) {
    return (
      <div className="space-y-4 p-6">
        <Button variant="ghost" onClick={handleBack}>
          <ArrowLeft className="mr-2 size-4" />
          Back to SBA
        </Button>

        <h1 className="text-2xl font-semibold">
          {className} SBA Results
        </h1>

        <p className="text-sm text-muted-foreground">
          Loading SBA results...
        </p>
      </div>
    )
  }

  if (isError) {
    return (
      <div className="space-y-4 p-6">
        <Button variant="ghost" onClick={handleBack}>
          <ArrowLeft className="mr-2 size-4" />
          Back to SBA
        </Button>

        <h1 className="text-2xl font-semibold">
          {className} SBA Results
        </h1>

        <p className="text-sm text-destructive">
          {error instanceof Error
            ? error.message
            : 'Failed to load SBA results.'}
        </p>

        <Button variant="outline" onClick={() => refetch()}>
          <RefreshCw className="mr-2 size-4" />
          Try again
        </Button>
      </div>
    )
  }

  const students = data?.students ?? []
  const subjects = data?.subjects ?? []

  return (
    <div className="space-y-6 p-6">

      {/* Page header */}
      <div className="flex flex-wrap items-center justify-between gap-4">

        <div className="flex items-center gap-3">

          <Button
            variant="outline"
            size="icon"
            onClick={handleBack}
          >
            <ArrowLeft className="size-4" />
          </Button>

          <div>
            <h1 className="text-2xl font-semibold tracking-tight">
              {className} SBA Results
            </h1>

            <p className="mt-1 text-sm text-muted-foreground">
              School-Based Assessment summary
            </p>
          </div>

        </div>

        <Button
          variant="outline"
          onClick={() => refetch()}
          disabled={isFetching}
        >
          <RefreshCw
            className={`mr-2 size-4 ${isFetching ? 'animate-spin' : ''}`}
          />
          Refresh
        </Button>

      </div>

      {/* Summary cards */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">

        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium">
              Class
            </CardTitle>
            <FileSpreadsheet className="size-4 text-muted-foreground" />
          </CardHeader>

          <CardContent>
            <div className="text-2xl font-semibold">
              {className}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium">
              Students
            </CardTitle>
            <Users className="size-4 text-muted-foreground" />
          </CardHeader>

          <CardContent>
            <div className="text-2xl font-semibold">
              {students.length}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium">
              Subjects
            </CardTitle>
            <BookOpen className="size-4 text-muted-foreground" />
          </CardHeader>

          <CardContent>
            <div className="text-2xl font-semibold">
              {subjects.length}
            </div>
          </CardContent>
        </Card>

      </div>

      {/* Results table */}
      <Card>

        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <FileSpreadsheet className="size-5" />
            SBA Results
          </CardTitle>
        </CardHeader>

        <CardContent>

          {students.length === 0 ? (

            <div className="flex flex-col items-center justify-center py-12 text-center">

              <FileSpreadsheet className="mb-3 size-10 text-muted-foreground" />

              <h2 className="font-medium">
                No SBA results found
              </h2>

              <p className="mt-1 text-sm text-muted-foreground">
                This class does not have any student results yet.
              </p>

            </div>

          ) : (

            <div className="overflow-x-auto">

              <Table>

                <TableHeader>
                  <TableRow>

                    <TableHead className="min-w-[60px]">
                      #
                    </TableHead>

                    <TableHead className="min-w-[120px]">
                      Student ID
                    </TableHead>

                    <TableHead className="min-w-[200px]">
                      Full Name
                    </TableHead>

                    {subjects.map((subject) => (
                      <TableHead
                        key={subject}
                        className="text-center"
                      >
                        {subject}
                      </TableHead>
                    ))}

                    <TableHead className="text-center">
                      Total
                    </TableHead>

                    <TableHead className="text-center">
                      Average
                    </TableHead>

                    <TableHead className="text-center">
                      Raw Score
                    </TableHead>

                    <TableHead className="text-center">
                      Aggregate
                    </TableHead>

                    <TableHead className="text-center">
                      Position
                    </TableHead>

                  </TableRow>
                </TableHeader>

                <TableBody>

                  {students.map((student, index) => (

                    <TableRow key={student.studentId || index}>

                      <TableCell>
                        {index + 1}
                      </TableCell>

                      <TableCell>
                        {student.studentId}
                      </TableCell>

                      <TableCell className="font-medium">
                        {student.fullName}
                      </TableCell>

                      {subjects.map((subject) => (
                        <TableCell
                          key={subject}
                          className="text-center"
                        >
                          {formatValue(student.subjectScores?.[subject])}
                        </TableCell>
                      ))}

                      <TableCell className="text-center font-medium">
                        {formatValue(student.total)}
                      </TableCell>

                      <TableCell className="text-center">
                        {formatValue(student.average)}
                      </TableCell>

                      <TableCell className="text-center">
                        {formatValue(student.rawScore)}
                      </TableCell>

                      <TableCell className="text-center">
                        {formatValue(student.aggregate)}
                      </TableCell>

                      <TableCell className="text-center">
                        {formatValue(student.position)}
                      </TableCell>

                    </TableRow>

                  ))}

                </TableBody>

              </Table>

            </div>

          )}

        </CardContent>

      </Card>

    </div>
  )
}
