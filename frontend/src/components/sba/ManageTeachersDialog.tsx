import { useState } from 'react'
import {
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'

import { Loader2, Plus, Trash2, ChevronDown, ChevronRight, Users } from 'lucide-react'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Avatar,
  AvatarFallback,
} from '@/components/ui/avatar'

import {
  removeSBAAcademicTeacher,
  // assignSBATeacher,
  removeSBATeacher,
  // type SBATeacher,
} from '@/api/sba'

import {
  assignSBAAcademicTeacher,
  // removeSBAAcademicTeacher,
  type SBATeacher,
  type SBATeacherAssignment,
} from '@/api/sba'

// import { sbaTeachersQueryOptions } from '@/queries/sbaQueries'
import {
  // sbaTeachersQueryOptions,
  sbaTeacherAssignmentsQueryOptions,
} from '@/queries/sbaQueries'

interface ManageTeachersDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  spreadsheetId: string
  spreadsheetName: string
}


const JHS_SUBJECTS = [
  'Mathematics',
  'English Language',
  'Science',
  'Social Studies',
  'Computing',
  'Career Technology',
  'Creative Arts and Design',
  'Religious and Moral Education',
  'Ghanaian Language',
  'French',
]

export function ManageTeachersDialog({ open, onOpenChange,spreadsheetId, spreadsheetName}: ManageTeachersDialogProps) {

  const queryClient = useQueryClient()

  const classNumber = Number(spreadsheetName.match(/\d+/)?.[0] ?? 0)

  const isPrimaryClass = classNumber >= 1 && classNumber <= 6
  const isJHSClass = classNumber >= 7 && classNumber <= 9

  const [email, setEmail] = useState('')
  const [selectedTeacher, setSelectedTeacher] = useState<SBATeacher | null>(null)
  const [selectedAcademicAssignment, setSelectedAcademicAssignment] =
    useState<SBATeacherAssignment | null>(null)
  const [teacherName, setTeacherName] = useState('')
  const [selectedSubject, setSelectedSubject] = useState('')

  const [errorMessage, setErrorMessage] = useState('')
  const [successMessage, setSuccessMessage] = useState('')
  const [showAcademicAssignments, setShowAcademicAssignments] = useState(true)

  // const {
  //   data: teachers = [],
  //   isLoading,
  //   isError,
  //   error,
  //   refetch,
  // } = useQuery(sbaTeachersQueryOptions(spreadsheetId))


  const {
    data: academicAssignments = [],
    isLoading: isAcademicAssignmentsLoading,
    isError: isAcademicAssignmentsError,
    refetch: refetchAcademicAssignments,
  } = useQuery(sbaTeacherAssignmentsQueryOptions())


  const classAcademicAssignments = academicAssignments.filter(
    (assignment) => assignment.className === spreadsheetName,
  )


  async function refreshTeachers() {
    await queryClient.invalidateQueries({
      queryKey: ['sba', 'teachers', spreadsheetId],
    })
  }

  // const assignMutation = useMutation({
  //   mutationFn: (teacherEmail: string) =>
  //     assignSBATeacher(spreadsheetId, teacherEmail),

  //   onSuccess: async () => {
  //     setEmail('')
  //     setErrorMessage('')
  //     setSuccessMessage('Teacher assigned successfully.')

  //     await refreshTeachers()
  //   },

  //   onError: (error) => {
  //     setErrorMessage(
  //       error instanceof Error
  //         ? error.message
  //         : 'Failed to assign teacher.'
  //     )
  //   },
  // })

  const assignMutation = useMutation({
    mutationFn: (assignment: SBATeacherAssignment) =>
      assignSBAAcademicTeacher(spreadsheetId, assignment),

    onSuccess: async () => {
      setEmail('')
      setTeacherName('')
      setSelectedSubject('')
      setErrorMessage('')
      setSuccessMessage('Teacher assigned successfully.')

      await Promise.all([
        refreshTeachers(),
        queryClient.invalidateQueries({
          queryKey: ['sba', 'academic-teacher-assignments'],
        }),
      ])
    },

    onError: (error) => {
      setErrorMessage(
        error instanceof Error
          ? error.message
          : 'Failed to assign teacher.',
      )
    },
  })

  const removeMutation = useMutation({
    mutationFn: (teacherEmail: string) =>
      removeSBATeacher(spreadsheetId, teacherEmail),

    onSuccess: async () => {
      setSelectedTeacher(null)
      setErrorMessage('')
      setSuccessMessage('Teacher access removed successfully.')

      await refreshTeachers()
    },

    onError: (error) => {
      setErrorMessage(
        error instanceof Error
          ? error.message
          : 'Failed to remove teacher.'
      )
    },
  })


  const removeAcademicAssignmentMutation = useMutation({
    mutationFn: (assignment: SBATeacherAssignment) =>
      removeSBAAcademicTeacher(
        spreadsheetId,
        assignment.teacherEmail,
        assignment.className,
        assignment.subject,
      ),

    onSuccess: async () => {
      setSelectedAcademicAssignment(null)
      setErrorMessage('')
      setSuccessMessage('Academic teacher assignment removed successfully.')

      await Promise.all([
        refreshTeachers(),
        queryClient.invalidateQueries({
          queryKey: ['sba', 'academic-teacher-assignments'],
        }),
      ])
    },

    onError: (error) => {
      setErrorMessage(
        error instanceof Error
          ? error.message
          : 'Failed to remove academic teacher assignment.',
      )
    },
  })

  // const isPending = assignMutation.isPending || removeMutation.isPending
  // const isPending =  assignMutation.isPending || removeMutation.isPending
  const isPending =
  assignMutation.isPending ||
  removeMutation.isPending ||
  removeAcademicAssignmentMutation.isPending

  // function getInitials(teacher: SBATeacher) {
  //   const name = teacher.name?.trim()

  //   if (!name) {
  //     return teacher.email
  //       .split('@')[0]
  //       .slice(0, 2)
  //       .toUpperCase()
  //   }

  //   return name
  //     .split(/\s+/)
  //     .slice(0, 2)
  //     .map((part) => part[0])
  //     .join('')
  //     .toUpperCase()
  // }

  function getAssignmentLabel(assignment: SBATeacherAssignment) {
    return assignment.subject
      ? assignment.subject
      : 'Class Teacher'
  }

  // function handleAssign(event: React.FormEvent<HTMLFormElement>) {
  //   event.preventDefault()

  //   const normalizedEmail = email.trim()

  //   if (
  //     !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(normalizedEmail)
  //   ) {
  //     setErrorMessage('Please enter a valid email address.')
  //     return
  //   }

  //   setErrorMessage('')
  //   setSuccessMessage('')
  //   assignMutation.mutate(normalizedEmail)
  // }

  function handleAssign(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()

    const normalizedEmail = email.trim().toLowerCase()
    const normalizedName = teacherName.trim()

    if (!normalizedName) {
      setErrorMessage('Please enter the teacher name.')
      return
    }

    if (
      !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(normalizedEmail)
    ) {
      setErrorMessage('Please enter a valid email address.')
      return
    }

    if (!isPrimaryClass && !isJHSClass) {
      setErrorMessage('Unable to determine the class level.')
      return
    }

    if (isJHSClass && !selectedSubject) {
      setErrorMessage('Please select a subject.')
      return
    }

    setErrorMessage('')
    setSuccessMessage('')

    const assignment: SBATeacherAssignment = {
      className: spreadsheetName,
      teacherName: normalizedName,
      teacherEmail: normalizedEmail,
      subject: isPrimaryClass ? '' : selectedSubject,
    }

    assignMutation.mutate(assignment)
  }

  function handleRemove() {
    if (!selectedTeacher) return

    setErrorMessage('')
    setSuccessMessage('')

    removeMutation.mutate(selectedTeacher.email)
  }

  function handleRemoveAcademicAssignment() {
    if (!selectedAcademicAssignment) return

    setErrorMessage('')
    setSuccessMessage('')

    removeAcademicAssignmentMutation.mutate(
      selectedAcademicAssignment,
    )
  }

  function handleClose(value: boolean) {
    if (!value && isPending) return

    if (!value) {
      setSelectedTeacher(null)
      setSelectedAcademicAssignment(null)
      setErrorMessage('')
      setSuccessMessage('')
      setEmail('')
    }

    onOpenChange(value)
  }

  return (
    <Dialog open={open} onOpenChange={handleClose}>
      <DialogContent className="sm:max-w-lg max-h-[85vh] flex flex-col overflow-hidden">

        <DialogHeader>
          <DialogTitle>SBA TEACHER ACCESS MANAGEMENT</DialogTitle>

          <DialogDescription>
            Manage teacher access to {spreadsheetName} SBA.
          </DialogDescription>
        </DialogHeader>

          <div className="flex-1 overflow-y-auto min-h-0 pr-2">

            {/* Assign teacher */}
            {/* <form onSubmit={handleAssign} className="space-y-3">

              <h3 className="text-sm font-semibold">
                Assign a teacher
              </h3>

              <div className="flex gap-2">

                <Input
                  type="email"
                  placeholder="teacher@example.com"
                  value={email}
                  onChange={(event) => {
                    setEmail(event.target.value)
                    setErrorMessage('')
                    setSuccessMessage('')
                  }}
                  disabled={isPending}
                />

                <Button
                  type="submit"
                  disabled={isPending || !email.trim()}
                >
                  {assignMutation.isPending ? (
                    <Loader2 className="h-4 w-4 animate-spin" />
                  ) : (
                    <>
                      <Plus className="mr-2 h-4 w-4" />
                      Assign
                    </>
                  )}
                </Button>

              </div>

              <p className="text-xs text-muted-foreground">
                The teacher will receive Editor access to this spreadsheet.
              </p>

            </form> */}
            {/* Assign teacher */}
            <form onSubmit={handleAssign} className="space-y-3">
              <h3 className="text-sm font-semibold">
                {isPrimaryClass ? 'Assign a class teacher' : isJHSClass ? 'Assign a subject teacher' : 'Assign a teacher'}
              </h3>

              {/* Teacher name */}
              <Input
                type="text"
                placeholder="Teacher's full name"
                value={teacherName}
                onChange={(event) => {
                  setTeacherName(event.target.value)
                  setErrorMessage('')
                  setSuccessMessage('')
                }}
                disabled={isPending}
              />

              {/* Teacher email */}
              <Input
                type="email"
                placeholder="teacher@example.com"
                value={email}
                onChange={(event) => {
                  setEmail(event.target.value)
                  setErrorMessage('')
                  setSuccessMessage('')
                }}
                disabled={isPending}
              />

              {/* Subject selection for JHS */}
              {isJHSClass && (
                <div className="space-y-2">
                  <label className="text-sm font-medium">
                    Subject
                  </label>

                  <select
                    value={selectedSubject}
                    onChange={(event) => {
                      setSelectedSubject(event.target.value)
                      setErrorMessage('')
                      setSuccessMessage('')
                    }}
                    disabled={isPending}
                    className="h-9 w-full rounded-md border bg-background px-3 text-sm"
                  >
                    <option value="">
                      Select a subject
                    </option>

                    {JHS_SUBJECTS.map((subject) => (
                      <option key={subject} value={subject}>
                        {subject}
                      </option>
                    ))}
                  </select>
                </div>
              )}

              {/* Assignment type */}
              {/* <div className="rounded-md bg-muted p-3">
                <p className="text-xs text-muted-foreground">
                  {isPrimaryClass
                    ? `${spreadsheetName} â€” Class teacher assignment`
                    : isJHSClass
                      ? `${spreadsheetName} â€” Subject teacher assignment`
                      : 'Unknown class'}
                </p>
              </div> */}

              <Button
                type="submit"
                disabled={
                  isPending ||
                  !teacherName.trim() ||
                  !email.trim() ||
                  (isJHSClass && !selectedSubject)
                }
                className="w-full"
              >
                {assignMutation.isPending ? (
                  <>
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                    Assigning...
                  </>
                ) : (
                  <>
                    <Plus className="mr-2 h-4 w-4" />
                    Assign Teacher
                  </>
                )}
              </Button>

              {/* <p className="text-xs text-muted-foreground">
                The teacher will receive Editor access to this SBA spreadsheet.
              </p> */}
            </form>

          <div className="border-t mt-3" />
         {/* Academic assignments */}
          <div className="space-y-3">
            {/* Section header */}
            <Button
              variant="ghost"
              className="w-full justify-between px-2"
              onClick={() => setShowAcademicAssignments((prev) => !prev)}
            >
              <div className="flex items-center gap-2">
                <Users className="h-4 w-4" />

                <span className="text-sm font-semibold">
                  Academic Assignments
                </span>

                <span className="text-xs text-muted-foreground">
                  ({classAcademicAssignments.length})
                </span>
              </div>

              {showAcademicAssignments ? (
                <ChevronDown className="h-4 w-4" />
              ) : (
                <ChevronRight className="h-4 w-4" />
              )}
            </Button>

            {/* Collapsible content */}
            {showAcademicAssignments && (
              <div className="space-y-3">
                <p className="px-2 text-xs text-muted-foreground">
                  Teachers with editor access to this SBA.
                </p>

                {/* Loading */}
                {isAcademicAssignmentsLoading && (
                  <div className="flex justify-center py-6">
                    <Loader2 className="h-5 w-5 animate-spin" />
                  </div>
                )}

                {/* Error */}
                {isAcademicAssignmentsError && (
                  <div className="rounded-md border p-3">
                    <p className="text-sm text-destructive">
                      Unable to load academic assignments.
                    </p>

                    <Button
                      variant="outline"
                      size="sm"
                      className="mt-2"
                      onClick={() => refetchAcademicAssignments()}
                    >
                      Try again
                    </Button>
                  </div>
                )}

                {/* Empty state */}
                {!isAcademicAssignmentsLoading &&
                  !isAcademicAssignmentsError &&
                  classAcademicAssignments.length === 0 && (
                    <div className="rounded-md border p-4 text-center">
                      <p className="text-sm text-muted-foreground">
                        No academic teachers assigned to {spreadsheetName}.
                      </p>
                    </div>
                  )}

                {/* Assignment list */}
                {!isAcademicAssignmentsLoading &&
                  !isAcademicAssignmentsError &&
                  classAcademicAssignments.length > 0 && (
                    <div className="max-h-60 space-y-2 overflow-y-auto pr-1">
                      {classAcademicAssignments.map((assignment) => (
                        <div
                          key={`${assignment.className}-${assignment.subject}-${assignment.teacherEmail}`}
                          className="flex items-center gap-3 rounded-lg border p-3"
                        >
                          {/* Teacher avatar */}
                          <Avatar className="shrink-0">
                            <AvatarFallback>
                              {assignment.teacherName
                                .split(/\s+/)
                                .slice(0, 2)
                                .map((part) => part[0])
                                .join('')
                                .toUpperCase()}
                            </AvatarFallback>
                          </Avatar>

                          {/* Teacher information */}
                          <div className="min-w-0 flex-1">
                            <p className="truncate text-sm font-medium">
                              {assignment.teacherName}
                            </p>

                            <p className="truncate text-xs text-muted-foreground">
                              {assignment.teacherEmail}
                            </p>

                            <p className="text-xs font-medium text-primary">
                              {getAssignmentLabel(assignment)}
                            </p>
                          </div>

                          {/* Remove assignment */}
                          <Button
                            variant="ghost"
                            size="icon"
                            className="shrink-0 text-destructive hover:text-destructive"
                            disabled={isPending}
                            onClick={() => {
                              setSelectedAcademicAssignment(assignment)
                              setSelectedTeacher(null)
                              setErrorMessage('')
                              setSuccessMessage('')
                            }}
                          >
                            <Trash2 className="h-4 w-4" />
                          </Button>
                        </div>
                      ))}
                    </div>
                  )}
              </div>
            )}
          </div>

          {/* Assigned teachers */}
          {/* <div className="space-y-3">

            <div className="flex items-center justify-between">
              <h3 className="text-sm font-semibold">
                Assigned teachers
              </h3>

              <span className="text-xs text-muted-foreground">
                {teachers.length} teachers
              </span>
            </div>

            {isLoading && (
              <div className="flex justify-center py-8">
                <Loader2 className="h-5 w-5 animate-spin" />
              </div>
            )}

            {isError && (
              <div className="rounded-md border p-4">
                <p className="text-sm text-destructive">
                  {error instanceof Error
                    ? error.message
                    : 'Unable to retrieve teachers.'}
                </p>

                <Button
                  variant="outline"
                  size="sm"
                  className="mt-3"
                  onClick={() => refetch()}
                >
                  Try again
                </Button>
              </div>
            )}

            {!isLoading && !isError && teachers.length === 0 && (
              <div className="flex flex-col items-center py-8 text-center">

                <Users className="mb-2 h-9 w-9 text-muted-foreground" />

                <p className="text-sm font-medium">
                  No teachers assigned
                </p>

                <p className="text-xs text-muted-foreground">
                  Assign a teacher using the form above.
                </p>

              </div>
            )}

            {!isLoading && !isError && teachers.length > 0 && (
              <div className="max-h-60 space-y-2 overflow-y-auto">

                {teachers.map((teacher) => (
                  <div
                    key={teacher.email}
                    className="flex items-center justify-between gap-3 rounded-lg border p-3"
                  >

                    <div className="flex min-w-0 items-center gap-3">

                      <Avatar>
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
                      disabled={isPending}
                      onClick={() => {
                        setSelectedTeacher(teacher)
                        setErrorMessage('')
                        setSuccessMessage('')
                      }}
                    >
                      <Trash2 className="h-4 w-4" />
                    </Button>

                  </div>
                ))}

              </div>
            )}

          </div> */}

          {/* Removal confirmation */}
          {selectedTeacher && (
            <div className="rounded-lg border border-destructive/30 bg-destructive/5 p-4">

              <p className="text-sm font-semibold">
                Confirm removal
              </p>

              <p className="mt-1 text-sm text-muted-foreground">
                Remove {selectedTeacher.email}'s access to this spreadsheet?
              </p>

              <div className="mt-3 flex justify-end gap-2">

                <Button
                  variant="outline"
                  size="sm"
                  disabled={isPending}
                  onClick={() => setSelectedTeacher(null)}
                >
                  Cancel
                </Button>

                <Button
                  variant="destructive"
                  size="sm"
                  disabled={isPending}
                  onClick={handleRemove}
                >
                  {removeMutation.isPending ? (
                    <>
                      <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                      Removing...
                    </>
                  ) : (
                    'Confirm removal'
                  )}
                </Button>

              </div>

            </div>
          )}

          {/* Academic assignment removal confirmation */}
            {selectedAcademicAssignment && (
              <div className="rounded-lg border border-destructive/30 bg-destructive/5 p-4">
                <p className="text-sm font-semibold">
                  Confirm academic assignment removal
                </p>

                <p className="mt-1 text-sm text-muted-foreground">
                  Remove {selectedAcademicAssignment.teacherName} from{' '}
                  {selectedAcademicAssignment.className}
                  {selectedAcademicAssignment.subject
                    ? ` (${selectedAcademicAssignment.subject})`
                    : ' (Class Teacher)'}?
                  This will also remove their spreadsheet access.
                </p>

                <div className="mt-3 flex justify-end gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={isPending}
                    onClick={() => setSelectedAcademicAssignment(null)}
                  >
                    Cancel
                  </Button>

                  <Button
                    variant="destructive"
                    size="sm"
                    disabled={isPending}
                    onClick={handleRemoveAcademicAssignment}
                  >
                    {removeAcademicAssignmentMutation.isPending ? (
                      <>
                        <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                        Removing...
                      </>
                    ) : (
                      'Confirm removal'
                    )}
                  </Button>
                </div>
              </div>
            )}

          {/* Feedback */}
          {errorMessage && (
            <p className="text-sm text-destructive">
              {errorMessage}
            </p>
          )}

          {successMessage && (
            <p className="text-sm text-green-600">
              {successMessage}
            </p>
          )}

        </div>

      </DialogContent>
    </Dialog>
  )
}
