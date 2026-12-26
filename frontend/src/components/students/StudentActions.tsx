import {
    MoreHorizontal,
    Pencil,
    ClipboardList,
    Trash2,
  } from 'lucide-react'

  import { Button } from '@/components/ui/button'

  import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
  } from '@/components/ui/dropdown-menu'

  import type { Student } from '@/api/students'

  interface StudentActionsProps {
    student: Student
    onEdit: (student: Student) => void
    onViewResults: (student: Student) => void
    onDelete: (student: Student) => void
  }

  export function StudentActions({
    student,
    onEdit,
    onViewResults,
    onDelete,
  }: StudentActionsProps) {
    return (
      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8"
              aria-label={`Actions for ${student.full_name}`}
            />
          }
        >
          <MoreHorizontal className="h-4 w-4" />
        </DropdownMenuTrigger>

        <DropdownMenuContent align="end" className="w-40">
          <DropdownMenuItem onClick={() => onEdit(student)}>
            <Pencil className="mr-2 h-4 w-4" />
            Edit
          </DropdownMenuItem>

          <DropdownMenuItem onClick={() => onViewResults(student)}>
            <ClipboardList className="mr-2 h-4 w-4" />
            Results
          </DropdownMenuItem>

          <DropdownMenuSeparator />

          <DropdownMenuItem
            variant="destructive"
            onClick={() => onDelete(student)}
          >
            <Trash2 className="mr-2 h-4 w-4" />
            Delete
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    )
  }
