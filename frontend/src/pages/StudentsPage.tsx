import { useMemo, useState,useEffect } from 'react'
import {
  Search,
  Plus,
  Users,
  // MoreHorizontal,
  UserRound,
  FileSpreadsheet,
  StepForward,
  Trash2,

} from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
// import { Badge } from '@/components/ui/badge'
import {
  Card,
  CardContent,
  CardDescription,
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

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'

import { Checkbox } from '@/components/ui/checkbox'
import { useQuery } from '@tanstack/react-query'
import { studentsQueryOptions } from '@/queries/studentQueries'

import { StudentActions } from '@/components/students/StudentActions'
import { type Student} from '@/api/students'
import {StudentRegistrationForm} from '@/components/students/StudentRegistrationForm'
import { useDeleteStudent, useDeleteStudents, useImportStudentsFromExcel } from '@/queries/studentMutations'


export default function StudentsPage() {
  const [selectedStudent, setSelectedStudent] = useState<Student | null>(null)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [search, setSearch] = useState('')
  const [classFilter, setClassFilter] = useState('All')
  const [genderFilter, setGenderFilter] = useState('All')
  const [currentPage, setCurrentPage] = useState(1)
  const [selectedStudentIds, setSelectedStudentIds] = useState<Set<string>>(
    new Set(),
  )
  const [bulkDeleteDialogOpen, setBulkDeleteDialogOpen] = useState(false)
  const [bulkDeleting, setBulkDeleting] = useState(false)


  const studentsPerPage = 4

  const [registrationOpen, setRegistrationOpen] = useState(false)

  const { data: students = [], isLoading, isError, error} = useQuery(studentsQueryOptions())

  console.log('Students data:', students)


  const deleteStudentMutation = useDeleteStudent()
  const deleteStudentsMutation = useDeleteStudents()
  const importStudentsMutation = useImportStudentsFromExcel()
  const isDeleting = deleteStudentMutation.isPending || deleteStudentsMutation.isPending
  const importing = importStudentsMutation.isPending

  useEffect(() => {
    setCurrentPage(1)
  }, [search, classFilter, genderFilter])

  useEffect(() => {
    const existingIds = new Set(
      students?.map((student) => student.student_id),
    )

    setSelectedStudentIds((previous) => {
      const next = new Set(
        [...previous].filter((id) => existingIds.has(id)),
      )

      return next.size === previous.size ? previous : next
    })
  }, [students])



// Calculations
  const classes = useMemo(
    () => [...new Set(students?.map((student) => student.class))].sort(),
    [students],
  )


  const filteredStudents = useMemo(() => {
    const query = search.trim().toLowerCase()

    return students?.filter((student) => {
      const matchesSearch =
        student.full_name.toLowerCase().includes(query) ||
        student.student_id.toLowerCase().includes(query)

      const matchesClass =
        classFilter === 'All' || student.class === classFilter

      const matchesGender =
        genderFilter === 'All' || student.gender === genderFilter

      return matchesSearch && matchesClass && matchesGender
    })
  }, [students, search, classFilter, genderFilter])

  const totalPages = Math.ceil(filteredStudents?.length / studentsPerPage) || 1

  const startIndex = (currentPage - 1) * studentsPerPage

  const currentStudents = filteredStudents?.slice(
    startIndex,
    startIndex + studentsPerPage,
  ) || []


  const toggleStudentSelection = (id: string) => {
    setSelectedStudentIds((previous) => {
      const next = new Set(previous)

      if (next.has(id)) {
        next.delete(id)
      } else {
        next.add(id)
      }

      return next
    })
  }

  const toggleSelectAll = (checked: boolean) => {
    setSelectedStudentIds((previous) => {
      const next = new Set(previous)

      if (checked) {
        // Select all students on the current page.
        students.forEach((student) => {
          next.add(student.student_id)
        })
      } else {
        // Deselect students on the current page only.
        students.forEach((student) => {
          next.delete(student.student_id)
        })
      }

      return next
    })
  }




// Handlers
  const handleImportStudentsFromExcel = async () => {
    try {

      const res = await importStudentsMutation.mutateAsync()

      toast.success('Students imported successfully!', {
        description: `${res.imported} students have been added to the records.`,
        duration: 3000,
      })

    } catch (error) {

      const  errMsg =  error instanceof Error ? error.message :
        String(error) || 'Failed to import students from Google Sheets.'

      toast.error('Import failed', {
        description: errMsg,
        duration: 3000,
      })

    }
  }

  const handleDeleteStudent = async () => {
    if (!selectedStudent) return



    try {

      await deleteStudentMutation.mutateAsync({
        student_id: selectedStudent.student_id,
        fullName: selectedStudent.full_name,
        klass: selectedStudent.class,
        gender: selectedStudent.gender,
      })

      setDeleteDialogOpen(false)
      setSelectedStudent(null)

      toast.success('Student deleted successfully!', {
        description: `${selectedStudent.full_name} has been removed from the student records.`,
        duration: 3000,
      })

    } catch (error) {
      console.error('Student deletion failed:', error)

      toast.error('Failed to delete student', {
        description:
          error instanceof Error
            ? error.message
            : String(error) || 'An unexpected error occurred.',
        duration: 5000,
      })
    }
  }

  const handleBulkDelete = async () => {
    if (selectedStudentIds.size === 0) return

    const selectedStudents = students.filter((student) =>
      selectedStudentIds.has(student.student_id),
    ).map((student) => ({
      student_id: student.student_id,
      fullName: student.full_name,
      klass: student.class,
      gender: student.gender,
    }))

    if (selectedStudents.length === 0) {
      toast.error('No students selected.')
      return
    }

    setBulkDeleting(true)

    try {

      await deleteStudentsMutation.mutateAsync(selectedStudents)

      // const records = await fetchStudents()
      // setStudents(records)

      setSelectedStudentIds(new Set())
      setBulkDeleteDialogOpen(false)

      toast.success('Students deleted successfully!', {
        description: `${selectedStudents.length} student(s) have been deleted.`,
        duration: 3000,
      })
    } catch (error) {
      console.error('Bulk student deletion failed:', error)

      toast.error('Failed to delete students', {
        description:
          error instanceof Error
            ? error.message
            : String(error) || 'An unexpected error occurred.',
        duration: 5000,
      })
    } finally {
      setBulkDeleting(false)
    }
  }





  if (isLoading) {
    return (
      <div className="p-6 text-sm text-muted-foreground">
        Loading students...
      </div>
    )
  }

  if (isError) {
    return (
      <div className="p-6 text-sm text-destructive">
        Failed to load students: {error.message}
      </div>
    )
  }

  return (
    <div className="space-y-2">
      {/* Page heading */}
      <div className="flex flex-col gap-1  sm:flex-row sm:items-center">
        <div>
          {/* <h2 className="text-2xl tracking-tight md:text-3xl text-left">
            Students
          </h2> */}
          {/* <p className="mt-1 text-sm text-muted-foreground">
            Manage student records and class assignments.
          </p> */}
        </div>
          <Button
            variant="outline"
            onClick={handleImportStudentsFromExcel}
            disabled={importing}
          >
            <FileSpreadsheet className="mr-2 h-4 w-4" />

            {importing ? 'Importing...' : 'Import from Excel'}
          </Button>

          <Button
            onClick={() => {
              // setFormSuccess('')
              setRegistrationOpen(true)
            }}
          >
            <Plus className="mr-2 h-4 w-4" />
            Add Student
          </Button>
          {selectedStudentIds.size > 0 && (
            <Button
              variant="destructive"
              onClick={() => setBulkDeleteDialogOpen(true)}
            >
              <Trash2 className="mr-2 h-4 w-4" />
              Delete Selected ({selectedStudentIds.size})
            </Button>
          )}
      </div>



      {/* Summary cards */}
      <div className="grid gap-5 sm:grid-cols-2 xl:grid-cols-3">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">
              Total Students
            </CardTitle>
            <Users className="size-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{students?.length}</div>
            <p className="text-xs text-muted-foreground">
              Sample records displayed
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">
              Classes Represented
            </CardTitle>
            <UserRound className="size-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{classes.length}</div>
            <p className="text-xs text-muted-foreground">
              Classes with sample records
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">
              Filtered Results
            </CardTitle>
            <Search className="size-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">
              {filteredStudents?.length}
            </div>
            <p className="text-xs text-muted-foreground">
              Students matching your filters
            </p>
          </CardContent>
        </Card>
      </div>

      {/* Student table */}
      <Card >
        <CardHeader>
          {/* <CardTitle>Student Directory</CardTitle> */}
          <CardDescription>
            Search student records and filter by class or gender.
          </CardDescription>
        </CardHeader>

        <CardContent>
          {/* Search and filters */}
          <div className="mb-5 flex flex-col gap-3 lg:flex-row">
            <div className="relative flex-1">
              <Search className="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                value={search}
                onChange={(event) => setSearch(event.target.value)}
                placeholder="Search by student name or ID..."
                className="pl-9"
                aria-label="Search students"
              />
            </div>

            <select
              value={classFilter}
              onChange={(event) => setClassFilter(event.target.value)}
              className="h-10 rounded-md border bg-background px-3 text-sm"
              aria-label="Filter by class"
            >
              <option value="All">All classes</option>
              {classes.map((className) => (
                <option key={className} value={className}>
                  {className}
                </option>
              ))}
            </select>

            <select
              value={genderFilter}
              onChange={(event) => setGenderFilter(event.target.value)}
              className="h-10 rounded-md border bg-background px-3 text-sm"
              aria-label="Filter by gender"
            >
              <option value="All">All genders</option>
              <option value="Male">Male</option>
              <option value="Female">Female</option>
            </select>
          </div>

          {/* Table */}
          <div className="overflow-x-auto rounded-md border ">
            {isLoading ? (
              <div className="flex h-24 items-center justify-center text-muted-foreground">
                Loading students...
                </div>
                ) : error ? (
                  <div className="flex h-24 items-center justify-center text-destructive">
                    {error}
                  </div>
                ) : (
            <Table>
              <TableHeader>
                <TableRow className="h-6 hover:bg-muted/50">
                <TableHead className="w-10">
                    <Checkbox
                      checked={
                        students?.length > 0 &&
                        students.every((student) =>
                          selectedStudentIds.has(student.student_id),
                        )
                      }
                      indeterminate={
                        students?.some((student) =>
                          selectedStudentIds.has(student.student_id),
                        ) &&
                        !students.every((student) =>
                          selectedStudentIds.has(student.student_id),
                        )
                      }
                      onCheckedChange={(checked) => toggleSelectAll(checked === true)}
                      aria-label="Select all students on this page"
                    />
                  </TableHead>
                  <TableHead className="text-left  px-3 py-1.5 text-xs">Student ID</TableHead>
                  <TableHead className="text-left  px-3 py-1.5 text-xs">Full Name</TableHead>
                  <TableHead className="text-left  px-3 py-1.5 text-xs">Class</TableHead>
                  <TableHead className="text-left  px-3 py-1.5 text-xs">Gender</TableHead>
                  <TableHead className="text-right  px-3 py-1.5 text-xs">Actions</TableHead>
                </TableRow>
              </TableHeader>

              <TableBody className='p-0'>
                {
                  !students ? (
                    <TableRow>
                      <TableCell
                        colSpan={5}
                        className="h-24 text-center text-muted-foreground"
                      >
                        No student registered. Please add new student
                      </TableCell>
                    </TableRow>
                  ) :
                  filteredStudents?.length > 0 ? (
                    currentStudents.map((student) => (
                      <TableRow key={student.student_id} className="h-6 hover:bg-muted/50">

                        <TableCell className="w-10">
                          <Checkbox
                            checked={selectedStudentIds.has(student.student_id)}
                            onCheckedChange={() => toggleStudentSelection(student.student_id)}
                            aria-label={`Select ${student.full_name}`}
                          />
                        </TableCell>
                        <TableCell className="px-3  text-xs text-left">
                          {student.student_id}
                        </TableCell>

                        <TableCell className="px-3  text-xs text-left">{student.full_name}</TableCell>

                        <TableCell className="px-3   text-xs text-left">
                          {/* <Badge variant="secondary"> */}
                            {student.class}
                          {/* </Badge> */}
                        </TableCell>

                        <TableCell className="px-3  text-xs text-left">{student.gender}</TableCell>

                        <TableCell className="text-right h-6">
                          {/* <Button
                            variant="ghost"
                            size="icon"
                            aria-label={`Actions for ${student.full_name}`}
                          >
                            <MoreHorizontal className="size-4" />
                          </Button> */}

                          <StudentActions
                            student={student}
                            onEdit={(student) => {
                              setSelectedStudent(student)
                              setRegistrationOpen(true)
                            }}
                            onViewResults={(student) => {
                              // We'll implement navigation to the student's results separately.
                              console.log('View results for:', student.student_id)
                            }}
                            onDelete={(student) => {
                              setSelectedStudent(student)
                              setDeleteDialogOpen(true)
                            }}
                          />
                        </TableCell>
                      </TableRow>
                    ))
                  ) : (
                    <TableRow>
                      <TableCell
                        colSpan={5}
                        className="h-24 text-center text-muted-foreground"
                      >
                        No students match your search or filters.
                      </TableCell>
                    </TableRow>
                  )

                }
              </TableBody>
            </Table>)}
          </div>

          {/* <p className="mt-4 text-sm text-muted-foreground">
            Showing {filteredStudents?.length} of {students?.length} sample
            students.
          </p> */}

          <div className="flex items-center gap-2 mt-1">
              <Button
                variant="outline"
                size="sm"
                disabled={currentPage <= 1}
                onClick={() =>
                  setCurrentPage((page) => Math.max(1, page - 1))
                }
              >
                <StepForward className="mr-2 h-4 w-4 rotate-180" />
              </Button>

              <span className="min-w-20 text-center text-xs">
                Page {totalPages === 0 ? 0 : currentPage} of {totalPages}
              </span>

              <Button
                variant="outline"
                size="sm"
                disabled={currentPage >= totalPages || totalPages === 0}
                onClick={() =>
                  setCurrentPage((page) => Math.min(totalPages, page + 1))
                }
              >
                <StepForward className="mr-2 h-4 w-4" />
              </Button>
          </div>
        </CardContent>
      </Card>

      {/* Student Form */}
        {/* <StudentRegistrationForm
          open={registrationOpen}
          onOpenChange={(open) => {
            setRegistrationOpen(open)

            if (!open) {
              setSelectedStudent(null)
            }
          }}
          student={selectedStudent}

        /> */}

      <StudentRegistrationForm
        open={registrationOpen}
        onOpenChange={(open) => {
          setRegistrationOpen(open)

          if (!open) {
            setSelectedStudent(null)
          }
        }}
        student={selectedStudent}
      />
      <AlertDialog
        open={deleteDialogOpen}
        onOpenChange={(open) => {
          if (!isDeleting) {
            setDeleteDialogOpen(open)

            if (!open) {
              setSelectedStudent(null)
            }
          }
        }}
      >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Delete student?</AlertDialogTitle>

          <AlertDialogDescription>
            Are you sure you want to delete{' '}
            <span className="font-semibold text-foreground">
              {selectedStudent?.full_name}
            </span>
            ? This action cannot be undone.
          </AlertDialogDescription>
        </AlertDialogHeader>

        <AlertDialogFooter>
          <AlertDialogCancel disabled={isDeleting}>
            Cancel
          </AlertDialogCancel>

          <AlertDialogAction
            variant="destructive"
            disabled={isDeleting}
            onClick={(event) => {
              event.preventDefault()
              void handleDeleteStudent()
            }}
          >
            {isDeleting ? 'Deleting...' : 'Delete Student'}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
      </AlertDialog>

      <AlertDialog
        open={bulkDeleteDialogOpen}
        onOpenChange={(open) => {
          if (!bulkDeleting) {
            setBulkDeleteDialogOpen(open)
          }
        }}
      >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>
            Delete {selectedStudentIds.size} students?
          </AlertDialogTitle>

          <AlertDialogDescription>
            Are you sure you want to delete the selected student records?
            This action cannot be undone.
          </AlertDialogDescription>
        </AlertDialogHeader>

        <AlertDialogFooter>
          <AlertDialogCancel disabled={bulkDeleting}>
            Cancel
          </AlertDialogCancel>

          <AlertDialogAction
            variant="destructive"
            disabled={bulkDeleting}
            onClick={(event) => {
              event.preventDefault()
              void handleBulkDelete()
            }}
          >
            {bulkDeleting ? 'Deleting...' : 'Delete Students'}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
    </div>
  )
}
