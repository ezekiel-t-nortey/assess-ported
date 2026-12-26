import {
    MoreHorizontal,
    ExternalLink,
    FileSpreadsheet,
    Users,
  } from 'lucide-react'

  import { useState } from 'react'
  import { useNavigate } from '@tanstack/react-router'

//   import { toast } from 'sonner'

  import { Button } from '@/components/ui/button'
  // import AssignTeacherDialog from '@/components/ui/AssignTeacherDialog'

  import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
  } from '@/components/ui/dropdown-menu'

  // import { RemoveTeacherDialog } from '@/components/sba/RemoveTeacherDialog'
  import { ManageTeachersDialog } from '@/components/sba/ManageTeachersDialog'
//   interface SbaCardProps {
//     sba: {
//       name: string
//       spreadsheetId: string
//       [key: string]: any
//     }

//     Image: string

//     onView: (name: string) => void

//     onOpen: (id: string) => void

//     onManage: (id: string) => void
//   }

interface SbaCardProps {
    sba: {
      name: string
      spreadsheetId: string
      [key: string]: any
    }

    Image: string

    onView: (name: string) => void

    onOpen: (id: string) => void

    // onManage: (id: string) => void

    // onAssign: (spreadsheetId: string, email: string) => Promise<void>
  }

  export default function SbaCard({
    sba,
    Image,
    // onView,
    onOpen,

  }: SbaCardProps) {
    const navigate = useNavigate()
    // const [open, setOpen] = useState(false)
    // const [removeOpen, setRemoveOpen] = useState(false)
    // const [assignOpen, setAssignOpen] = useState(false)
    const [manageTeachersOpen, setManageTeachersOpen] = useState(false)
    // console.log(open)



    // const handleAction = (action: string) => {

    //     switch (action) {

    //       case 'View':
    //         onView(sba.name)
    //         break

    //       case 'Open sheet':
    //         onOpen(sba.spreadsheetId)
    //         break

    //       // case 'Assign teacher':
    //       //   setAssignOpen(true)
    //       //   break

    //       case 'Manage Teachers':
    //         setManageTeachersOpen(true)
    //         break

    //       // case 'Remove teacher':
    //       //   // We will implement this next.
    //       //   setRemoveOpen(true)
    //       //   break

    //     }

    // }

    const handleViewSheet = (className: string) => {

      navigate({
        to: '/sba/$className/results',
        params: { className },
      })
    }

    const handleAction = (action: string) => {
      switch (action) {

        case 'View':
          handleViewSheet(sba.name)
          // navigate({
          //   to: '/sba/$className',
          //   params: {
          //     className: sba.name,
          //   },
          // })
          break

        case 'Open sheet':
          onOpen(sba.spreadsheetId)
          break

        case 'Manage Teachers':
          setManageTeachersOpen(true)
          break
      }
    }


    const capitalizeWords = (value: string) => {

      return value
        .split(' ')
        .map(word =>
          word.charAt(0).toUpperCase() + word.slice(1)
        )
        .join(' ')

    }


    return (

      <article className="
        flex
        flex-col
        items-center
        justify-center
        relative
        hover:bg-zinc-50
        dark:hover:bg-neutral-950
        border
        border-slate-100
        dark:border-neutral-800
        pt-4
        pb-2
        mb-5
        min-h-42.5
        w-37.5
        rounded-sm
        transition-colors
      ">

        {/* Three-dot menu */}

        <div className="
          absolute
          top-0
          right-0
          flex
          items-center
          justify-center
        ">

          <DropdownMenu>

            <DropdownMenuTrigger
              render={
                <Button
                  variant="ghost"
                  size="icon"
                  className="size-8"
                  aria-label={`Actions for ${sba.name}`}
                >
                  <MoreHorizontal className="size-4" />
                </Button>
              }
            />

            <DropdownMenuContent align="end">

              <DropdownMenuItem
                onClick={() => handleAction('View')}
              >
                <FileSpreadsheet className="mr-2 size-4" />
                View
              </DropdownMenuItem>

              <DropdownMenuItem
                onClick={() => handleAction('Open sheet')}
              >
                <ExternalLink className="mr-2 size-4" />
                Open sheet
              </DropdownMenuItem>

              {/* <DropdownMenuItem
                onClick={() => handleAction('Assign teacher')}
              >
                <Users className="mr-2 size-4" />
                Assign teacher
              </DropdownMenuItem>

              <DropdownMenuItem
                onClick={() => handleAction('Remove teacher')}
              >
                <Users className="mr-2 size-4" />
                Remove teacher
              </DropdownMenuItem> */}

              <DropdownMenuItem
                 onClick={() => handleAction('Manage Teachers')}
              >
                <Users className="mr-2 h-4 w-4" />
                Manage Teachers
              </DropdownMenuItem>

            </DropdownMenuContent>

          </DropdownMenu>

        </div>


        {/* SBA Image */}

        <img
          src={Image}
          alt="SBA spreadsheet"
          className="w-[40%] z-10"
        />


        {/* SBA Name */}

        <div className="
          absolute
          bottom-1
          p-2
          text-center
          w-full
        ">

          <p className="
            text-sm
            text-slate-500
            dark:text-slate-400
          ">
            {capitalizeWords(sba.name)}
          </p>

        </div>

        {/* <AssignTeacherDialog
            open={assignOpen}
            setOpen={setAssignOpen}
            sbaName={sba.name}
            onAssign={(email:string) =>
                onAssign(sba.spreadsheetId, email)
            }
        />

        <RemoveTeacherDialog
          open={removeOpen}
          onOpenChange={setRemoveOpen}
          spreadsheetId={sba.spreadsheetId}
          spreadsheetName={sba.name}
        /> */}


        <ManageTeachersDialog
          open={manageTeachersOpen}
          onOpenChange={setManageTeachersOpen}
          spreadsheetId={sba.spreadsheetId}
          spreadsheetName={sba.name}
        />


      </article>

    )
  }
