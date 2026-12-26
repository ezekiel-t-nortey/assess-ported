import { useState } from 'react'
import {
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

import { Button } from '@/components/ui/button'

import {
  Avatar,
  AvatarFallback,
} from '@/components/ui/avatar'

import {
  Loader2,
  Trash2,
  Users,
  X,
} from 'lucide-react'

import {
  removeSBATeacher,
  type SBATeacher,
} from '@/api/sba'

import {
  sbaTeachersQueryOptions,
} from '@/queries/sbaQueries'

interface RemoveTeacherDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  spreadsheetId: string
  spreadsheetName: string
}

export function RemoveTeacherDialog({
  open,
  onOpenChange,
  spreadsheetId,
  spreadsheetName,
}: RemoveTeacherDialogProps) {

  const queryClient = useQueryClient()

  const [selectedTeacher, setSelectedTeacher] =
    useState<SBATeacher | null>(null)

  const [errorMessage, setErrorMessage] =
    useState('')

  // Retrieve assigned teachers.
  const {
    data: teachers = [],
    isLoading,
    isError,
    error,
    refetch,
  } = useQuery(sbaTeachersQueryOptions(spreadsheetId))

  // Remove teacher mutation.
  const removeMutation = useMutation({
    mutationFn: (teacherEmail: string) =>
      removeSBATeacher(spreadsheetId, teacherEmail),

    onSuccess: async () => {

      setSelectedTeacher(null)
      setErrorMessage('')

      await queryClient.invalidateQueries({
        queryKey: [
          'sba',
          'teachers',
          spreadsheetId,
        ],
      })
    },

    onError: (error) => {
      setErrorMessage(
        error instanceof Error
          ? error.message
          : 'Failed to remove teacher.'
      )
    },
  })

  // Generate teacher initials.
  function getInitials(teacher: SBATeacher) {

    const name = teacher.name?.trim()

    if (!name) {
      return teacher.email
        .split('@')[0]
        .slice(0, 2)
        .toUpperCase()
    }

    return name
      .split(/\s+/)
      .slice(0, 2)
      .map((part) => part.charAt(0))
      .join('')
      .toUpperCase()
  }

  function handleClose(value: boolean) {

    if (!value && removeMutation.isPending) {
      return
    }

    if (!value) {
      setSelectedTeacher(null)
      setErrorMessage('')
    }

    onOpenChange(value)
  }

  function handleRemove() {

    if (!selectedTeacher) return

    setErrorMessage('')

    removeMutation.mutate(selectedTeacher.email)
  }

  return (
    <Dialog
      open={open}
      onOpenChange={handleClose}
    >
      <DialogContent className="sm:max-w-md">

        <DialogHeader>

          <DialogTitle>
            Remove Teacher
          </DialogTitle>

          <DialogDescription>
            Manage teachers who have access to{' '}
            <strong>{spreadsheetName}</strong>.
          </DialogDescription>

        </DialogHeader>

        <div className="space-y-4">

          {/* Loading */}
          {isLoading && (
            <div className="flex items-center justify-center py-10">

              <Loader2 className="mr-2 h-5 w-5 animate-spin" />

              <span className="text-sm text-muted-foreground">
                Loading teachers...
              </span>

            </div>
          )}

          {/* Loading error */}
          {isError && !isLoading && (
            <div className="rounded-lg border border-destructive/30 bg-destructive/5 p-4">

              <p className="text-sm text-destructive">
                {error instanceof Error
                  ? error.message
                  : 'Unable to load assigned teachers.'}
              </p>

              <Button
                variant="outline"
                size="sm"
                className="mt-3"
                onClick={() => refetch()}
              >
                Try Again
              </Button>

            </div>
          )}

          {/* Empty state */}
          {!isLoading &&
            !isError &&
            teachers.length === 0 && (
              <div className="flex flex-col items-center justify-center py-10 text-center">

                <Users className="mb-3 h-10 w-10 text-muted-foreground" />

                <p className="font-medium">
                  No assigned teachers
                </p>

                <p className="mt-1 text-sm text-muted-foreground">
                  No teachers currently have Editor access.
                </p>

              </div>
            )}

          {/* Teacher list */}
          {!isLoading &&
            !isError &&
            teachers.length > 0 && (

              <div className="max-h-72 space-y-2 overflow-y-auto">

                {teachers.map((teacher) => (

                  <div
                    key={teacher.email}
                    className="flex items-center justify-between gap-3 rounded-lg border p-3"
                  >

                    <div className="flex min-w-0 items-center gap-3">

                      <Avatar className="h-10 w-10">

                        <AvatarFallback>
                          {getInitials(teacher)}
                        </AvatarFallback>

                      </Avatar>

                      <div className="min-w-0">

                        <p className="truncate text-sm font-medium">
                          {teacher.name || teacher.email}
                        </p>

                        <p className="truncate text-xs text-muted-foreground">
                          {teacher.email}
                        </p>

                      </div>

                    </div>

                    <Button
                      variant="ghost"
                      size="icon"
                      className="shrink-0 text-destructive hover:text-destructive"
                      disabled={removeMutation.isPending}
                      onClick={() => {
                        setSelectedTeacher(teacher)
                        setErrorMessage('')
                      }}
                      title="Remove teacher"
                    >
                      <Trash2 className="h-4 w-4" />
                    </Button>

                  </div>

                ))}

              </div>
            )}

          {/* Confirmation section */}
          {selectedTeacher && (

            <div className="rounded-lg border border-destructive/30 bg-destructive/5 p-4">

              <div className="flex items-start justify-between">

                <div>
                  <p className="text-sm font-semibold">
                    Confirm removal
                  </p>

                  <p className="mt-1 text-sm text-muted-foreground">
                    Remove {selectedTeacher.email}'s
                    access to this SBA spreadsheet?
                  </p>
                </div>

                <Button
                  variant="ghost"
                  size="icon"
                  className="h-7 w-7"
                  disabled={removeMutation.isPending}
                  onClick={() => setSelectedTeacher(null)}
                >
                  <X className="h-4 w-4" />
                </Button>

              </div>

              {errorMessage && (
                <p className="mt-3 text-sm text-destructive">
                  {errorMessage}
                </p>
              )}

              <div className="mt-4 flex justify-end gap-2">

                <Button
                  variant="outline"
                  size="sm"
                  disabled={removeMutation.isPending}
                  onClick={() => setSelectedTeacher(null)}
                >
                  Cancel
                </Button>

                <Button
                  variant="destructive"
                  size="sm"
                  disabled={removeMutation.isPending}
                  onClick={handleRemove}
                >

                  {removeMutation.isPending ? (
                    <>
                      <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                      Removing...
                    </>
                  ) : (
                    <>
                      <Trash2 className="mr-2 h-4 w-4" />
                      Remove Access
                    </>
                  )}

                </Button>

              </div>

            </div>

          )}

        </div>

      </DialogContent>
    </Dialog>
  )
}
