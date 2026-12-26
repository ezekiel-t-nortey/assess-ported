import { useQuery } from '@tanstack/react-query'
import {FileSpreadsheet} from 'lucide-react'
import { toast } from 'sonner'
import { sbaClassesQueryOptions } from '@/queries/sbaQueries'
import { Button } from '@/components/ui/button'


import Image from '@/assets/images/file.png'
import SbaCard from '@/components/sba/SbaCard'


export default function SBAPage() {

  const {
    data: classes = [],
    isLoading,
    isError,
    error,
    refetch,
  } = useQuery(sbaClassesQueryOptions())



  // Open spreadsheet.
  const handleOpenSheet = (spreadsheetId: string) => {

    if (!spreadsheetId) {
      toast.error('Spreadsheet ID is missing.')
      return
    }

    window.open(
      `https://docs.google.com/spreadsheets/d/${encodeURIComponent(spreadsheetId)}/edit`,
      '_blank',
      'noopener,noreferrer'
    )
  }


  // Open SBA results.
  const handleViewSheet = (className: string) => {

    console.log(`Opening SBA results for: ${className}`)

    // We will connect this to your SBA results route.
  }





  if (isLoading) {
    return (
      <div className="p-6">
        <p className="text-sm text-muted-foreground">
          Loading SBA classes...
        </p>
      </div>
    )
  }


  if (isError) {
    return (
      <div className="space-y-4 p-6">

        <p className="text-sm text-destructive">
          {error instanceof Error
            ? error.message
            : 'Failed to load SBA classes.'}
        </p>

        <Button
          variant="outline"
          onClick={() => refetch()}
        >
          Try again
        </Button>

      </div>
    )
  }


  return (

    <div className="w-full h-full p-4">

      {/* SBA Container */}

      <article className="w-full flex justify-center items-center">

        <div className="
          grid
          grid-cols-2
          sm:grid-cols-3
          lg:grid-cols-4
          max-w-2xl
          gap-4
          relative
        ">

          {classes.length > 0 ? (

            classes.map((item) => (

              <SbaCard
                key={item.spreadsheetId}
                sba={item}
                Image={Image}
                onView={handleViewSheet}
                onOpen={handleOpenSheet}
                // onManage={handleManageAccess}
                // onAssign={handleAssignTeacher}
              />

            ))

          ) : (

            <div className="
              col-span-full
              flex
              flex-col
              items-center
              justify-center
              py-12
              text-center
            ">

              <FileSpreadsheet className="
                size-10
                text-muted-foreground
                mb-3
              " />

              <h3 className="font-medium">
                No SBA classes found
              </h3>

              <p className="
                text-sm
                text-muted-foreground
                mt-1
              ">
                Complete school onboarding to create SBA spreadsheets.
              </p>

            </div>

          )}

        </div>

      </article>

    </div>
  )
}
