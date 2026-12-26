import { Skeleton } from "@/components/ui/skeleton"

export default function SBASheetSkeleton() {
  return (
    <div className="border bg-background p-4 shadow-sm">
      {/* Sheet title */}
      <div className="mb-4 space-y-2 text-center">
        <Skeleton className="mx-auto h-4 w-3/4" />
        <Skeleton className="mx-auto h-4 w-2/3" />
        <Skeleton className="mx-auto h-5 w-1/3" />
      </div>

      {/* Sheet metadata */}
      <div className="mb-4 flex flex-wrap justify-between gap-4">
        <Skeleton className="h-4 w-28" />
        <Skeleton className="h-4 w-28" />
        <Skeleton className="h-4 w-28" />
      </div>

      {/* Assessment table */}
      <div className="w-full overflow-hidden">
        <table className="w-full border-collapse">
          <thead>
            <tr>
              {Array.from({ length: 12 }).map((_, index) => (
                <th key={index} className="border p-2">
                  <Skeleton className="mx-auto h-6 w-full" />
                </th>
              ))}
            </tr>
          </thead>

          <tbody>
            {Array.from({ length: 8 }).map((_, rowIndex) => (
              <tr key={rowIndex}>
                {Array.from({ length: 12 }).map((_, colIndex) => (
                  <td key={colIndex} className="border p-2">
                    <Skeleton
                      className={`h-4 ${
                        colIndex === 1 ? "w-full" : "mx-auto w-8"
                      }`}
                    />
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* Averages */}
      <div className="mt-4 flex flex-wrap justify-between gap-4">
        <Skeleton className="h-4 w-32" />
        <Skeleton className="h-4 w-32" />
        <Skeleton className="h-4 w-32" />
      </div>
    </div>
  )
}
