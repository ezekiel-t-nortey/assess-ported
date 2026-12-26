// import { Link } from '@tanstack/react-router'
import { useDashboard, useAcademicPerformance } from '@/queries/dashboardQueries'
import {GetSchoolReport, ImportStudentsFromGoogle} from  "../../wailsjs/go/api/AssessAPI"

import {
  Card,
  CardContent,
  // CardHeader,
  // CardTitle,
  // CardDescription,
} from '@/components/ui/card'

import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'

import {
  Users,
  // FileText,
  ClipboardCheck,
  GraduationCap,
  // ArrowUpRight,
  // BookOpen,
  School,
  // ChartNoAxesCombined,
  // Clock,
  // ArrowRight,
  CalendarDays,
  RefreshCw,
} from 'lucide-react'

import type { LucideIcon } from 'lucide-react'
import AcademicPerformanceCharts from '@/components/dashboard/AcademicPerformanceCharts'


// --------------------------------------------------
// Types
// --------------------------------------------------

type DashboardStat = {
  title: string
  value: string
  description: string
  icon: LucideIcon
  iconClass: string
  desValue?: string
}


function DashboardStatCard({
  title,
  value,
  description,
  icon: Icon,
  iconClass,
  desValue,
}: DashboardStat) {
  return (
    <Card className="relative overflow-hidden gap-0 bg-transparent backdrop-blur-2xl py-0 shadow-none transition-all duration-200 hover:-translate-y-0.5 hover:shadow-md">
      <CardContent className="p-5">
        <div className="flex items-start justify-between">
          <div className="min-w-0 space-y-3">
            <p className="text-sm font-medium text-muted-foreground">
              {title}
            </p>

            <h3 className="text-3xl font-bold tracking-tight text-foreground">
              {value}
            </h3>
          </div>

          <div
            className={`flex size-11 shrink-0 items-center justify-center rounded-xl ${iconClass}`}
          >
            <Icon className="size-5" />
          </div>
        </div>

        <div className="mt-5 flex items-center gap-2 border-t pt-3">
          <span className="size-1.5 rounded-full bg-emerald-500" />

          <p className="truncate text-xs text-muted-foreground uppercase">
            {description} {desValue && (
              <span className="text-foreground">{desValue}</span>
            )}
          </p>
        </div>
      </CardContent>
    </Card>
  )
}


function DashboardLoading() {
  return (
    <div className="space-y-6 pb-6">
      <div className="space-y-2">
        <div className="h-7 w-40 animate-pulse rounded bg-muted" />
        <div className="h-4 w-72 max-w-full animate-pulse rounded bg-muted" />
      </div>

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {Array.from({ length: 4 }).map((_, index) => (
          <Card key={index} className="gap-3 py-4 shadow-none">
            <CardContent className="space-y-4 px-4">
              <div className="flex justify-between">
                <div className="space-y-2">
                  <div className="h-4 w-28 animate-pulse rounded bg-muted" />
                  <div className="h-7 w-16 animate-pulse rounded bg-muted" />
                </div>

                <div className="size-10 animate-pulse rounded-xl bg-muted" />
              </div>

              <div className="h-3 w-36 animate-pulse rounded bg-muted" />
            </CardContent>
          </Card>
        ))}
      </div>
    </div>
  )
}


function DashboardError({
  message,
  onRetry,
  isFetching,
}: {
  message: string
  onRetry: () => void
  isFetching: boolean
}) {
  return (
    <Card className="shadow-none">
      <CardContent className="flex min-h-64 flex-col items-center justify-center px-6 text-center">
        <div className="mb-4 flex size-12 items-center justify-center rounded-full bg-destructive/10">
          <RefreshCw className="size-5 text-destructive" />
        </div>

        <h2 className="text-base font-semibold">
          Unable to load dashboard
        </h2>

        <p className="mt-2 max-w-md text-sm text-muted-foreground">
          {message}
        </p>

        <Button
          onClick={onRetry}
          disabled={isFetching}
          className="mt-4"
          size="sm"
        >
          <RefreshCw
            className={`mr-2 size-4 ${isFetching ? 'animate-spin' : ''}`}
          />
          {isFetching ? 'Retrying...' : 'Try again'}
        </Button>
      </CardContent>
    </Card>
  )
}


// function EmptyState({
//   icon: Icon,
//   title,
//   description,
//   actionLabel,
//   actionPath,
// }: {
//   icon: LucideIcon
//   title: string
//   description: string
//   actionLabel?: string
//   actionPath?: '/results' | '/sba'
// }) {
//   return (
//     <div className="flex min-h-52 flex-col items-center justify-center rounded-lg border border-dashed bg-muted/20 px-4 text-center">
//       <div className="mb-3 flex size-12 items-center justify-center rounded-full bg-muted">
//         <Icon className="size-6 text-muted-foreground" />
//       </div>

//       <h3 className="text-sm font-semibold">
//         {title}
//       </h3>

//       <p className="mt-1 max-w-sm text-xs leading-5 text-muted-foreground">
//         {description}
//       </p>

//       {actionLabel && actionPath && (
//         <Button
//           variant="link"
//           size="sm"
//           className="mt-2"
//           render={<Link to={actionPath} />}
//         >
//           {actionLabel}
//           <ArrowRight className="ml-1 size-3.5" />
//         </Button>
//       )}
//     </div>
//   )
// }


// --------------------------------------------------
// Dashboard Page
// --------------------------------------------------

export default function DashboardPage() {

  const {
    data: dashboard,
    isLoading,
    isError,
    error,
    refetch,
    isFetching,
  } = useDashboard()

  const {
    data: academicPerformance,
    // isLoading: academicPerformanceLoading,
    // isError: academicPerformanceError,
  } = useAcademicPerformance()


  // Loading state
  if (isLoading) {
    return <DashboardLoading />
  }


  // Error state
  if (isError || !dashboard) {
    return (
      <DashboardError
        message={
          error instanceof Error
            ? error.message
            : 'An unexpected error occurred while loading dashboard data.'
        }
        onRetry={() => {
          void refetch()
        }}
        isFetching={isFetching}
      />
    )
  }


  // --------------------------------------------------
  // Academic Information
  // --------------------------------------------------

  const currentTerm = dashboard.currentTerm || 'Term not set'

  const academicYear =
    dashboard.currentAcademicYear || 'Academic year not set'


  // --------------------------------------------------
  // Dashboard Statistics
  // --------------------------------------------------

  const statistics: DashboardStat[] = [
    {
      title: 'Total Students',
      value: dashboard.totalStudents.toLocaleString(),
      description: '',
      icon: Users,
      iconClass: 'bg-blue-500/10 text-blue-600',
      desValue:`${dashboard.activeStudents.toLocaleString()} active`,
    },
    {
      title: 'Total Classes',
      value: dashboard.totalClasses.toLocaleString(),
      description: 'Registered classes',
      icon: School,
      iconClass: 'bg-violet-500/10 text-violet-600',
    },
    {
      title: 'Results Processed',
      value: dashboard.resultsProcessed.toLocaleString(),
      description: `${currentTerm} Â· ${academicYear}`,
      icon: ClipboardCheck,
      iconClass: 'bg-emerald-500/10 text-emerald-600',
    },
    {
      title: 'SBAs Processed',
      value:dashboard.mockCandidates.toLocaleString(),
      description:  `${currentTerm} Â· ${academicYear}`,
      icon: GraduationCap,
      iconClass: 'bg-orange-500/10 text-orange-600',
    },
  ]


  const handleImportStudents = async () => {
    console.log('Importing students from Google...');
    try {
      await ImportStudentsFromGoogle();
      alert('Students imported successfully!');
    } catch (error) {
      console.error('Error importing students:', error);
      alert('Failed to import students. Please try again.');
    }
  }

  const handleGetSchoolReports = async () => {
    const report = await GetSchoolReport({
      term: "term 1",
      academicYear: "2026/2027",
    });


    console.log("School Report:", report);
  }


  // --------------------------------------------------
  // Render
  // --------------------------------------------------

  return (
    <div className="space-y-6 pb-6">

      {/* Welcome Section */}
      <section className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">

        {/* <div className="space-y-1">
          <h1 className="text-2xl font-bold tracking-tight">
            Dashboard
          </h1>

          <p className="text-sm text-muted-foreground">
            Welcome back! Here's an overview of your school's academic activities.
          </p>
        </div> */}

        <div className="flex items-center gap-2">

          <Badge variant="outline" className="h-8 gap-2 px-3" onClick={handleGetSchoolReports}>
            <CalendarDays className="size-3.5" />
            {academicYear}
          </Badge>

          <Badge variant="secondary" className="h-8 px-3" onClick={handleImportStudents}>
            {currentTerm}
          </Badge>

        </div>

      </section>


      {/* School Overview */}
      <section className="space-y-3">

        <div className="flex items-center justify-between">
          <p className="text-base ">
            School Overview
          </p>
        </div>

        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          {statistics.map((stat) => (
            <DashboardStatCard
              key={stat.title}
              {...stat}
            />
          ))}
        </div>

      </section>


      {/* Academic Performance and SBA */}
      <section className="">
          {/* <AcademicPerformanceCharts performance={academicPerformance}/> */}
        {/* Academic Performance */}
        {academicPerformance && (
          <AcademicPerformanceCharts
            performance={academicPerformance}
          />
        )}


        {/* SBA Overview */}


      </section>


      {/* Quick Access and Recent Activities */}
      <section className="grid gap-4 lg:grid-cols-3">

        {/* Quick Access */}
        {/* <Card className="gap-4 py-5 shadow-none lg:col-span-2">

          <CardHeader>
            <CardTitle className="text-base">
              Quick Access
            </CardTitle>

            <CardDescription>
              Quickly access frequently used modules.
            </CardDescription>
          </CardHeader>

          <CardContent>

            <div className="grid gap-3 sm:grid-cols-2">

              {quickActions.map((action) => {
                const Icon = action.icon

                return (
                  <Link
                    key={action.title}
                    to={action.path}
                    className="group flex items-center gap-3 rounded-xl border p-4 transition-colors hover:border-primary/40 hover:bg-muted/40"
                  >

                    <div className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-muted transition-colors group-hover:bg-primary/10 group-hover:text-primary">
                      <Icon className="size-5" />
                    </div>

                    <div className="min-w-0 flex-1">
                      <h3 className="text-sm font-semibold">
                        {action.title}
                      </h3>

                      <p className="mt-1 text-xs text-muted-foreground">
                        {action.description}
                      </p>
                    </div>

                    <ArrowUpRight className="size-4 shrink-0 text-muted-foreground transition-transform group-hover:-translate-y-0.5 group-hover:translate-x-0.5" />

                  </Link>
                )
              })}

            </div>

          </CardContent>

        </Card> */}


        {/* Recent Activities */}
        {/* <Card className="gap-4 py-5 shadow-none">

          <CardHeader>
            <div className="flex items-center justify-between">
              <CardTitle className="text-base">
                Recent Activities
              </CardTitle>

              <Clock className="size-4 text-muted-foreground" />
            </div>

            <CardDescription>
              Recent activities in your school.
            </CardDescription>
          </CardHeader>

          <CardContent>

            <div className="flex min-h-48 flex-col items-center justify-center text-center">

              <div className="mb-3 flex size-11 items-center justify-center rounded-full bg-muted">
                <Clock className="size-5 text-muted-foreground" />
              </div>

              <h3 className="text-sm font-medium">
                Nothing to show yet
              </h3>

              <p className="mt-1 max-w-48 text-xs leading-5 text-muted-foreground">
                Your recent school activities will appear here.
              </p>

            </div>

          </CardContent>

        </Card> */}

      </section>

    </div>
  )
}
