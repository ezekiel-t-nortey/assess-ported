import { useState,useEffect } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { toast } from 'sonner'
import { type Student } from '@/api/students'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  // DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { useAddStudent, useUpdateStudent } from '@/queries/studentMutations'

// interface StudentRegistrationFormProps {
//   open: boolean
//   onOpenChange: (open: boolean) => void
//   onSuccess: () => Promise<void> | void
// }

interface StudentRegistrationFormProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onSuccess?: () => Promise<void> | void
  student?: Student | null
}

// interface StudentFormData {
//   fullName: string
//   class: string
//   gender: string
// }

// Old form implementation (commented out)
// export default function StudentRegistrationForm({
//   open,
//   onOpenChange,
//   onSuccess,
// }: StudentRegistrationFormProps) {
//   const [formData, setFormData] = useState<StudentFormData>({
//     fullName: '',
//     class: '',
//     gender: '',
//   })

//   const [saving, setSaving] = useState(false)
//   const [error, setError] = useState('')

//   const handleSubmit = async (
//     event: React.FormEvent<HTMLFormElement>,
//   ) => {
//     event.preventDefault()
//     setError('')

//     const fullName = formData.fullName.trim()
//     const studentClass = formData.class.trim()
//     const gender = formData.gender

//     if (!fullName || !studentClass || !gender) {
//       setError('Please complete all required fields.')
//       return
//     }

//     try {
//       setSaving(true)

//       await addStudent({
//         fullName,
//         klass: studentClass,
//         gender,
//       })

//       await onSuccess()
//       toast.success('Student registered successfully!', {
//         description: `${fullName} has been added to the student records.`,
//         duration: 3000,
//       })

//       setFormData({
//         fullName: '',
//         class: '',
//         gender: '',
//       })

//       onOpenChange(false)
//     } catch (err) {
//       console.error('Student registration failed:', err)


//       setError(
//         err instanceof Error
//           ? err.message
//           : String(err) || 'Failed to register student.',
//       )
//     } finally {
//       setSaving(false)
//     }
//   }

//   return (
//     <Dialog
//       open={open}
//       onOpenChange={(nextOpen) => {
//         if (!saving) {
//           onOpenChange(nextOpen)
//         }
//       }}
//     >
//       <DialogContent className="sm:max-w-2xl">
//         <DialogHeader>
//           <DialogTitle>Register New Student</DialogTitle>
//           <DialogDescription>
//             Enter the student's details. The student ID will
//             be generated automatically.
//           </DialogDescription>
//         </DialogHeader>

//         <form onSubmit={handleSubmit} className="space-y-5">
//           <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
//             <div className="space-y-2 sm:col-span-2">
//               <label
//                 htmlFor="student-full-name"
//                 className="text-sm font-medium"
//               >
//                 Full Name <span className="text-destructive">*</span>
//               </label>

//               <Input
//                 id="student-full-name"
//                 placeholder="Enter student's full name"
//                 value={formData.fullName}
//                 onChange={(event) =>
//                   setFormData((previous) => ({
//                     ...previous,
//                     fullName: event.target.value,
//                   }))
//                 }
//                 required
//                 disabled={saving}
//                 autoFocus
//               />
//             </div>

//             <div className="space-y-2">
//               <label
//                 htmlFor="student-class"
//                 className="text-sm font-medium"
//               >
//                 Class <span className="text-destructive">*</span>
//               </label>

//               <select
//                 id="student-class"
//                 value={formData.class}
//                 onChange={(event) =>
//                   setFormData((previous) => ({
//                     ...previous,
//                     class: event.target.value,
//                   }))
//                 }
//                 required
//                 disabled={saving}
//                 className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-sm outline-none focus-visible:ring-1 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50"
//               >
//                 <option value="">Select class</option>
//                 <option value="Nursery 2">Nursery 2</option>
//                 <option value="KG 1">KG 1</option>
//                 <option value="KG 2">KG 2</option>
//                 <option value="Basic 1">Basic 1</option>
//                 <option value="Basic 2">Basic 2</option>
//                 <option value="Basic 3">Basic 3</option>
//                 <option value="Basic 4">Basic 4</option>
//                 <option value="Basic 5">Basic 5</option>
//                 <option value="Basic 6">Basic 6</option>
//                 <option value="Basic 7">Basic 7</option>
//                 <option value="Basic 8">Basic 8</option>
//                 <option value="Basic 9">Basic 9</option>
//               </select>
//             </div>

//             <div className="space-y-2">
//               <label
//                 htmlFor="student-gender"
//                 className="text-sm font-medium"
//               >
//                 Gender <span className="text-destructive">*</span>
//               </label>

//               <select
//                 id="student-gender"
//                 value={formData.gender}
//                 onChange={(event) =>
//                   setFormData((previous) => ({
//                     ...previous,
//                     gender: event.target.value,
//                   }))
//                 }
//                 required
//                 disabled={saving}
//                 className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-sm outline-none focus-visible:ring-1 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50"
//               >
//                 <option value="">Select gender</option>
//                 <option value="Male">Male</option>
//                 <option value="Female">Female</option>
//               </select>
//             </div>
//           </div>

//           {
//             error &&  toast.success('Student registration failed!', {
//               description: error,
//               duration: 3000,
//             })
//           }

//           <DialogFooter>
//             <Button
//               type="button"
//               variant="outline"
//               onClick={() => onOpenChange(false)}
//               disabled={saving}
//             >
//               Cancel
//             </Button>

//             <Button type="submit" disabled={saving}>
//               {saving ? 'Registering...' : 'Register Student'}
//             </Button>
//           </DialogFooter>
//         </form>
//       </DialogContent>
//     </Dialog>
//   )
// }




// New form implementation with edit functionality
export function StudentRegistrationForm({  open, onOpenChange, student}: StudentRegistrationFormProps) {
  const [fullName, setFullName] = useState('')
  const [studentClass, setStudentClass] = useState('')
  const [gender, setGender] = useState('')


  const isEditing = Boolean(student)
  const updateMutation = useUpdateStudent()
  const addStudentMutation = useAddStudent()
  const saving =  addStudentMutation.isPending ||  updateMutation.isPending


  // Populate the form when editing, or clear it when registering.
  useEffect(() => {
    if (open) {
      setFullName(student?.full_name ?? '')
      setStudentClass(student?.class ?? '')
      setGender(student?.gender ?? '')
    }
  }, [open, student])

  const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()



    if (!fullName.trim() || !studentClass || !gender) {
      toast.error('Please complete all fields.')
      return
    }

    // setSaving(true)

    try {
      if (student) {
        // Update the existing student.

        await updateMutation.mutateAsync({
          student_id: student.student_id,
          fullName: fullName.trim(),
          klass: studentClass,
          gender,

        },
      {
        onSuccess: () => {
          toast.success('Student updated successfully!', {
            description: `${fullName.trim()}'s records have been updated.`,
            duration: 3000,
          })
        }
      })

      } else {
        // Register a new student.
        await addStudentMutation.mutateAsync({
          student_id: '',
          fullName: fullName.trim(),
          klass: studentClass,
          gender,
        },
        {
          onSuccess: () => {
            toast.success('Student registered successfully!', {
              description: `${fullName.trim()} has been added to the student records.`,
              duration: 3000,
            })
          }
        })

      }

      // Refresh the table.
      // await onSuccess()

      // Close the form.
      onOpenChange(false)
    } catch (error) {
      console.error('Student save failed:', error)

      toast.error(
        isEditing
          ? 'Failed to update student'
          : 'Failed to register student',
        {
          description:
            error instanceof Error
              ? error.message
              : String(error) || 'An unexpected error occurred.',
          duration: 5000,
        },
      )
    } finally {
      // setSaving(false)
    }
  }





  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>
            {isEditing ? 'Edit Student' : 'Register Student'}
          </DialogTitle>

          <DialogDescription>
            {isEditing
              ? 'Update the studentâ€™s information below.'
              : 'Enter the details of the new student.'}
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-2">
            <label htmlFor="fullName" className="text-sm font-medium">
              Full Name
            </label>

            <Input
              id="fullName"
              value={fullName}
              onChange={(event) => setFullName(event.target.value)}
              placeholder="Enter full name"
              required
            />
          </div>


          <div className="space-y-2">
               <label
                htmlFor="studentClass"
                className="text-sm font-medium"
              >
                Class <span className="text-destructive">*</span>
              </label>

              <select
                id="studentClass"
                value={studentClass}
                // onChange={(event) =>
                //   setFormData((previous) => ({
                //     ...previous,
                //     class: event.target.value,
                //   }))
                // }
                onChange={(event) => setStudentClass(event.target.value)}
                required
                disabled={saving}
                className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-sm outline-none focus-visible:ring-1 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50"
              >
                <option value="">Select class</option>
                <option value="Nursery 2">Nursery 2</option>
                <option value="KG 1">KG 1</option>
                <option value="KG 2">KG 2</option>
                <option value="Basic 1">Basic 1</option>
                <option value="Basic 2">Basic 2</option>
                <option value="Basic 3">Basic 3</option>
                <option value="Basic 4">Basic 4</option>
                <option value="Basic 5">Basic 5</option>
                <option value="Basic 6">Basic 6</option>
                <option value="Basic 7">Basic 7</option>
                <option value="Basic 8">Basic 8</option>
                <option value="Basic 9">Basic 9</option>
              </select>
            </div>

          <div className="space-y-2">
            <label htmlFor="gender" className="text-sm font-medium">
              Gender
            </label>

            <select
              id="gender"
              value={gender}
              onChange={(event) => setGender(event.target.value)}
              className="border-input bg-background h-9 w-full rounded-md border px-3 text-sm"
              required
            >
              <option value="" disabled>
                Select gender
              </option>
              <option value="Male">Male</option>
              <option value="Female">Female</option>
            </select>
          </div>

          <div className="flex justify-end gap-2">
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={saving}
            >
              Cancel
            </Button>

            <Button type="submit" disabled={saving}>
              {saving
                ? 'Saving...'
                : isEditing
                  ? 'Save Changes'
                  : 'Register Student'}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  )
}
