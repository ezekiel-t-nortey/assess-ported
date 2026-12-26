import { useState } from 'react'

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

import { Input } from '@/components/ui/input'

// import { Label } from '@/components/ui/label'

import { Button } from '@/components/ui/button'

import { Loader2, Mail } from 'lucide-react'


interface AssignTeacherDialogProps {
  open: boolean
  setOpen: (open: boolean) => void
  sbaName: string
  onAssign: (email: string) => Promise<void>
}


export default function AssignTeacherDialog({
  open,
  setOpen,
  sbaName,
  onAssign,
}: AssignTeacherDialogProps) {

  const [email, setEmail] = useState('')
  const [loading, setLoading] = useState(false)


  const handleSubmit = async (e: React.FormEvent) => {

    e.preventDefault()

    const teacherEmail = email.trim()

    if (!teacherEmail) {
      return
    }

    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(teacherEmail)) {
      return
    }

    if (!navigator.onLine) {
      return
    }

    try {

      setLoading(true)

      await onAssign(teacherEmail)

      setEmail('')
      setOpen(false)

    } catch (error) {

      console.error('Failed to assign teacher:', error)

    } finally {

      setLoading(false)

    }

  }


  const handleClose = (value: boolean) => {

    if (loading) return

    setOpen(value)

    if (!value) {
      setEmail('')
    }

  }


  return (

    <Dialog
      open={open}
      onOpenChange={handleClose}
    >

      <DialogContent className="sm:max-w-[425px]">

        <form onSubmit={handleSubmit}>

          <DialogHeader>

            <DialogTitle>
              Assign Teacher
            </DialogTitle>

            <DialogDescription>
              Assign a teacher to {sbaName}.
              The teacher will receive access to the SBA spreadsheet.
            </DialogDescription>

          </DialogHeader>


          <div className="grid gap-3 py-6">

            <label htmlFor="teacher-email">
              Teacher Email Address
            </label>

            <div className="relative">

              <Mail className="
                absolute
                left-3
                top-1/2
                -translate-y-1/2
                size-4
                text-muted-foreground
              " />

              <Input
                id="teacher-email"
                type="email"
                placeholder="teacher@example.com"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                className="pl-10"
                required
                disabled={loading}
              />

            </div>

          </div>


          <DialogFooter>

            <Button
              type="button"
              variant="outline"
              onClick={() => handleClose(false)}
              disabled={loading}
            >
              Cancel
            </Button>

            <Button
              type="submit"
              disabled={loading || !email.trim()}
            >

              {loading && (
                <Loader2 className="mr-2 size-4 animate-spin" />
              )}

              {loading ? 'Assigning...' : 'Assign Teacher'}

            </Button>

          </DialogFooter>

        </form>

      </DialogContent>

    </Dialog>

  )

}
