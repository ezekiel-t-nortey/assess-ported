import { useState } from 'react'
import {
  Eye,
  EyeOff,
  LockKeyhole,
  Loader2,
} from 'lucide-react'

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

import assessLogo from "../../assets/images/assess-icon-32.png"

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { login as authenticate } from '@/api/auth'
import { useAuth } from './AuthGate'

interface LoginDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onSuccess: () => void
}

export default function LoginDialog({
  open,
  onOpenChange,
  onSuccess,
}: LoginDialogProps) {
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const { schoolData } = useAuth()
 const  icon = schoolData?.logoPath ?? assessLogo

  async function handleLogin(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()

    setError('')
    setLoading(true)

    try {
      await authenticate(password)

      setPassword('')
      onOpenChange(false)
      onSuccess()
    } catch {
      setError('Incorrect password. Please try again.')
    } finally {
      setLoading(false)
    }
  }

  function handleOpenChange(value: boolean) {
    if (loading) return

    if (!value) {
      setPassword('')
      setError('')
      setShowPassword(false)
    }

    onOpenChange(value)
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="sm:max-w-105 backdrop-blur-lg backdrop-saturate-150 backdrop bg-neutral-100/55">
        <DialogHeader className="items-center text-center">
          <div className="mb-3 flex size-14 items-center justify-center rounded-2xl bg-primary text-primary-foreground">
            <img src={icon} alt="" />
          </div>

          <DialogTitle className="text-2xl font-bold">
            Welcome back!
          </DialogTitle>

          <DialogDescription>
            Enter your password to continue to Assess.
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleLogin} className="mt-4 space-y-5">
          <div className="space-y-2">
            <label
              htmlFor="login-password"
              className="text-sm font-medium"
            >
              Password
            </label>

            <div className="relative">
              <LockKeyhole className="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />

              <Input
                id="login-password"
                type={showPassword ? 'text' : 'password'}
                placeholder="Enter your password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete="current-password"
                disabled={loading}
                autoFocus
                required
                className="h-11 pl-10 pr-11"
              />

              <button
                type="button"
                onClick={() => setShowPassword((previous) => !previous)}
                className="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
                aria-label={showPassword ? 'Hide password' : 'Show password'}
              >
                {showPassword ? (
                  <EyeOff className="size-4" />
                ) : (
                  <Eye className="size-4" />
                )}
              </button>
            </div>
          </div>

          {error && (
            <div
              role="alert"
              className="rounded-lg border border-destructive/30 bg-destructive/10 px-3 py-2.5 text-sm text-destructive"
            >
              {error}
            </div>
          )}

          <Button
            type="submit"
            disabled={loading || !password.trim()}
            className="h-11 w-full"
          >
            {loading ? (
              <>
                <Loader2 className="mr-2 size-4 animate-spin" />
                Signing in...
              </>
            ) : (
              'Login to Assess'
            )}
          </Button>
        </form>

        <p className="text-center text-xs text-muted-foreground">
          Your school workspace is protected.
        </p>
      </DialogContent>
    </Dialog>
  )
}
