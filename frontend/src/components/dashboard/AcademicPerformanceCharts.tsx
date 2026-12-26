import {
  PieChart,
  Pie,
  Cell,
  ResponsiveContainer,
  Tooltip,
  Legend,
  XAxis,
  YAxis,
  CartesianGrid,
  BarChart,
  Bar,
  LabelList,
  LineChart,
  Line,
} from 'recharts'

import { getAcademicPerformance } from '@/api/dashboard'
import studentImage from '@/assets/images/student_icon.png'

type AcademicPerformanceData = Awaited<
  ReturnType<typeof getAcademicPerformance>
>

interface AcademicPerformanceChartsProps {
  performance: AcademicPerformanceData
}

const AGGREGATE_CATEGORIES = [
  'Distinction',
  'Good',
  'Credit',
  'Pass',
  'Fail',
] as const

const AGGREGATE_COLORS = [
  '#3B82F6',
  '#8B5CF6',
  '#10B981',
  '#F59E0B',
  '#EF4444',
]

const AGGREGATE_RANGES = [
  '6â€“9',
  '10â€“15',
  '16â€“20',
  '21â€“24',
  '25+',
]

const DEPARTMENTS = [
  {
    name: 'Lower Primary',
    classes: 'Basic 1â€“3',
    color: 'blue',
  },
  {
    name: 'Upper Primary',
    classes: 'Basic 4â€“6',
    color: 'violet',
  },
  {
    name: 'High School',
    classes: 'Basic 7â€“8',
    color: 'emerald',
  },
] as const

function formatPercentage(value: number | null | undefined) {
  const safeValue = Number(value)

  return Number.isFinite(safeValue)
    ? `${safeValue.toFixed(1)}%`
    : '0.0%'
}

function formatNumber(value: number | null | undefined) {
  const safeValue = Number(value)

  return Number.isFinite(safeValue)
    ? safeValue.toLocaleString()
    : '0'
}

function getDepartmentColor(color: string) {
  switch (color) {
    case 'blue':
      return {
        background: 'bg-blue-500/5 dark:bg-blue-500/10',
        text: 'text-blue-600 dark:text-blue-400',
      }

    case 'violet':
      return {
        background: 'bg-violet-500/5 dark:bg-violet-500/10',
        text: 'text-violet-600 dark:text-violet-400',
      }

    default:
      return {
        background: 'bg-emerald-500/5 dark:bg-emerald-500/10',
        text: 'text-emerald-600 dark:text-emerald-400',
      }
  }
}

export default function AcademicPerformanceCharts({
  performance,
}: AcademicPerformanceChartsProps) {
  // --------------------------------------------------
  // Normalize backend data
  // --------------------------------------------------

  const subjectPerformance = performance?.subjectPerformance ?? []

  const departmentPerformance =
    performance?.bestStudentsByDepartment ?? []

  const aggregateDistribution =
    performance?.aggregateDistribution ?? []

  // --------------------------------------------------
  // Summary indicators
  // --------------------------------------------------

  const overallAverage = Number(performance?.overallAverage ?? 0)
  const passRate = Number(performance?.passRate ?? 0)
  const failureRate = Number(performance?.failureRate ?? 0)

  // --------------------------------------------------
  // Aggregate distribution data
  // --------------------------------------------------

  const aggregateData = AGGREGATE_CATEGORIES.map((category) => {
    const item = aggregateDistribution.find(
      (entry) => entry.category === category,
    )

    return {
      name: category,
      count: Math.max(0, Number(item?.count ?? 0)),
    }
  })

  const totalStudents = aggregateData.reduce(
    (sum, item) => sum + item.count,
    0,
  )

  const visibleAggregateData = aggregateData.filter(
    (item) => item.count > 0,
  )

  // --------------------------------------------------
  // Historical performance trend
  // --------------------------------------------------

  // The cast allows the chart to remain compatible with
  // generated API types that may not yet include this field.

  const trendSource = (
    performance as AcademicPerformanceData & {
      overallAverageTrend?: {
        term: string
        academicYear: string
        overallAverage: number
      }[] | null
    }
  )?.overallAverageTrend

  const trendData = (trendSource ?? []).map((item) => ({
    ...item,
    label: `${item.term} Â· ${item.academicYear}`,
    overallAverage: Number(item.overallAverage ?? 0),
  }))

  // --------------------------------------------------
  // Render
  // --------------------------------------------------

  return (
    <div className="space-y-6 bg-transparent">

      {/* ==================================================
          ACADEMIC PERFORMANCE SUMMARY
      ================================================== */}

      <section className="space-y-3">
        <div>
          <h3 className="text-sm font-bold uppercase tracking-wide text-foreground">
            Academic Performance
          </h3>

          <p className="text-xs text-muted-foreground">
            Overview of students' examination performance
          </p>
        </div>

        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">

          {/* Overall Average */}
          <div className="rounded-lg border bg-blue-500/5 p-4 dark:bg-blue-500/10">
            <p className="text-xs font-medium text-blue-600 dark:text-blue-400">
              Overall Average
            </p>

            <p className="mt-2 text-2xl font-bold text-foreground">
              {formatPercentage(overallAverage)}
            </p>
          </div>

          {/* Pass Rate */}
          <div className="rounded-lg border bg-emerald-500/5 p-4 dark:bg-emerald-500/10">
            <p className="text-xs font-medium text-emerald-600 dark:text-emerald-400">
              Pass Rate
            </p>

            <p className="mt-2 text-2xl font-bold text-foreground">
              {formatPercentage(passRate)}
            </p>
          </div>

          {/* Failure Rate */}
          <div className="rounded-lg border bg-orange-500/5 p-4 dark:bg-orange-500/10">
            <p className="text-xs font-medium text-orange-600 dark:text-orange-400">
              Failure Rate
            </p>

            <p className="mt-2 text-2xl font-bold text-foreground">
              {formatPercentage(failureRate)}
            </p>
          </div>

        </div>
      </section>


      {/* ==================================================
          DEPARTMENT PERFORMANCE
      ================================================== */}

      <section className="space-y-3">
        <div>
          <h3 className="text-sm font-bold uppercase tracking-wide text-foreground">
            Department Performance
          </h3>

          <p className="text-xs text-muted-foreground">
            Best-performing student in each academic department
          </p>
        </div>

        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">

          {DEPARTMENTS.map((department) => {
            const student = departmentPerformance.find(
              (item) => item.department === department.name,
            )

            const colors = getDepartmentColor(department.color)

            return (
              <div
                key={department.name}
                className="overflow-hidden rounded-lg border bg-card"
              >
                <div
                  className={`border-b px-4 py-3 ${colors.background}`}
                >
                  <p className={`text-xs  ${colors.text}`}>
                    {department.name}
                  </p>

                  {/* <p className="text-xs text-muted-foreground">
                    {department.classes}
                  </p> */}
                </div>

                <div className="p-4 flex flex-row-reverse min-h-24  justify-between gap-3">

                  {student ? (
                    <>
                      <div className="rounded-lg bg-muted/30 p-3 text-center">
                        <img
                          src={studentImage}
                          alt="Student"
                          className="h-12 w-12 rounded-full object-cover"
                        />
                      </div>


                      <div className="mt-4 flex flex-col text-left">
                        <p className="text-xs text-muted-foreground">Id#: {student.studentId}</p>
                          <p className="text-xs text-muted-foreground">Name: {student.fullName}</p>
                          <p className="text-xs text-muted-foreground">
                            Class:{student.class || 'N/A'}
                          </p>

                          <p className="text-xs text-muted-foreground">
                            Ave. Score: {formatPercentage(student.averageScore)}
                          </p>




                      </div>
                    </>
                  ) : (
                    <div className="flex min-h-24 items-center justify-center text-sm text-muted-foreground">
                      No performance data available.
                    </div>
                  )}

                </div>
              </div>
            )
          })}

        </div>
      </section>


      {/* ==================================================
          AGGREGATE DISTRIBUTION
      ================================================== */}

      <section className="overflow-hidden rounded-lg border bg-card">

        <div className="border-b px-5 py-3">
          <h3 className="text-sm font-bold uppercase tracking-wide text-foreground">
            Aggregate Distribution
          </h3>

          <p className="text-xs text-muted-foreground">
            Distribution of students by their six-subject aggregate
          </p>
        </div>

        <div className="grid grid-cols-1 items-center gap-4 p-5 md:grid-cols-[minmax(0,1.8fr)_minmax(280px,1fr)]">

          {/* Donut Chart */}

          <div className="h-105 w-full min-w-0">

            {totalStudents > 0 ? (
              <ResponsiveContainer width="100%" height="100%">
                <PieChart>
                  <Pie
                    data={visibleAggregateData}
                    dataKey="count"
                    nameKey="name"
                    cx="50%"
                    cy="46%"
                    innerRadius={105}
                    outerRadius={165}
                    paddingAngle={3}
                    label={({ percent }) =>
                      `${((percent ?? 0) * 100).toFixed(0)}%`
                    }
                    labelLine
                  >
                    {visibleAggregateData.map((entry) => {
                      const index = aggregateData.findIndex(
                        (item) => item.name === entry.name,
                      )

                      return (
                        <Cell
                          key={entry.name}
                          fill={AGGREGATE_COLORS[index]}
                        />
                      )
                    })}
                  </Pie>

                  <Tooltip
                    formatter={(value) => [
                      formatNumber(Number(value)),
                      'Students',
                    ]}
                  />

                  <Legend verticalAlign="bottom" />
                </PieChart>
              </ResponsiveContainer>
            ) : (
              <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
                No aggregate data available.
              </div>
            )}

          </div>


          {/* Aggregate Category Summary */}

          <div className="grid grid-cols-1 gap-3">

            {aggregateData.map((item, index) => {
              const percentage =
                totalStudents > 0
                  ? (item.count / totalStudents) * 100
                  : 0

              return (
                <div
                  key={item.name}
                  className="flex items-center justify-between gap-3 rounded-lg bg-muted/40 p-3"
                >
                  <div
                    className="flex min-h-14 flex-1 flex-col justify-center px-3 text-white"
                    style={{
                      backgroundColor: AGGREGATE_COLORS[index],
                    }}
                  >
                    <p className="text-xs font-bold uppercase">
                      {item.name}
                    </p>

                    <p className="mt-1 text-xs opacity-80">
                      {AGGREGATE_RANGES[index]}
                    </p>
                  </div>

                  <div className="min-w-16 text-right">
                    <p className="text-xl font-bold text-foreground">
                      {formatNumber(item.count)}
                    </p>

                    <p className="text-xs text-muted-foreground">
                      {percentage.toFixed(1)}%
                    </p>
                  </div>
                </div>
              )
            })}

          </div>

        </div>
      </section>


      {/* ==================================================
          SUBJECT PERFORMANCE
      ================================================== */}

      <section className="overflow-hidden rounded-lg border bg-card">

        <div className="border-b bg-violet-500/5 px-5 py-3 dark:bg-violet-500/10">
          <h3 className="text-sm font-bold uppercase tracking-wide text-violet-700 dark:text-violet-400">
            Subject Performance
          </h3>

          <p className="text-xs text-muted-foreground">
            Comparison of average examination scores across subjects
          </p>
        </div>

        <div className="h-87.5 w-full p-4">

          {subjectPerformance.length > 0 ? (
            <ResponsiveContainer width="100%" height="100%">
              <BarChart
                data={subjectPerformance}
                margin={{
                  top: 25,
                  right: 20,
                  left: 0,
                  bottom: 10,
                }}
              >
                <CartesianGrid
                  strokeDasharray="3 3"
                  vertical={false}
                  stroke="hsl(var(--border))"
                />

                <XAxis
                  dataKey="subject"
                  tick={{
                    fontSize: 12,
                    fill: '#7C3AED',
                  }}
                  axisLine={false}
                  tickLine={false}
                  interval={0}
                />

                <YAxis
                  domain={[0, 100]}
                  tickFormatter={(value) => `${value}%`}
                  tick={{
                    fontSize: 12,
                    fill: '#7C3AED',
                  }}
                  axisLine={false}
                  tickLine={false}
                />

                <Tooltip
                  formatter={(value) => [
                    formatPercentage(Number(value)),
                    'Average Score',
                  ]}
                />

                <Bar
                  dataKey="averageScore"
                  name="Average Score"
                  fill="#7C3AED"
                  radius={[5, 5, 0, 0]}
                  maxBarSize={45}
                >
                  <LabelList
                    dataKey="averageScore"
                    position="top"
                    formatter={(value) =>
                      formatPercentage(Number(value))
                    }
                    style={{
                      fontSize: 11,
                      fontWeight: 600,
                      fill: '#7C3AED',
                    }}
                  />
                </Bar>

              </BarChart>
            </ResponsiveContainer>
          ) : (
            <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
              No subject performance data available.
            </div>
          )}

        </div>
      </section>


      {/* ==================================================
          OVERALL ACADEMIC PERFORMANCE TREND
      ================================================== */}

      <section className="overflow-hidden rounded-lg border bg-card">

        <div className="border-b px-5 py-3">
          <h3 className="text-sm font-bold uppercase tracking-wide text-foreground">
            Overall Academic Performance Trend
          </h3>

          <p className="text-xs text-muted-foreground">
            Overall average scores across the last five academic terms
          </p>
        </div>

        <div className="h-87.5 w-full p-4">

          {trendData.length > 0 ? (
            <ResponsiveContainer width="100%" height="100%">
              <LineChart
                data={trendData}
                margin={{
                  top: 15,
                  right: 20,
                  left: 0,
                  bottom: 10,
                }}
              >
                <CartesianGrid
                  strokeDasharray="3 3"
                  vertical={false}
                  stroke="hsl(var(--border))"
                />

                <XAxis
                  dataKey="label"
                  tick={{
                    fontSize: 12,
                  }}
                  tickLine={false}
                  axisLine={false}
                  interval={0}
                />

                <YAxis
                  domain={[0, 100]}
                  tickFormatter={(value) => `${value}%`}
                  tick={{
                    fontSize: 12,
                  }}
                  tickLine={false}
                  axisLine={false}
                />

                <Tooltip
                  formatter={(value) => [
                    formatPercentage(Number(value)),
                    'Overall Average',
                  ]}
                  labelFormatter={(label) => String(label)}
                />

                <Line
                  type="monotone"
                  dataKey="overallAverage"
                  name="Overall Average"
                  stroke="#7C3AED"
                  strokeWidth={3}
                  dot={{
                    r: 5,
                    fill: '#7C3AED',
                  }}
                  activeDot={{
                    r: 7,
                  }}
                  connectNulls
                />

              </LineChart>
            </ResponsiveContainer>
          ) : (
            <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
              No historical performance data available.
            </div>
          )}

        </div>
      </section>

    </div>
  )
}
