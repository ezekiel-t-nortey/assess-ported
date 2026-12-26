import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { GetSchoolInformation, UpdateSchoolInformation }  from "../../../wailsjs/go/api/AssessAPI"
import { Building2, ImagePlus, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { SelectSchoolLogo, GetSchoolLogoDataURL, } from "../../../wailsjs/go/main/App";

export interface SchoolInformation {
  name: string
  address: string
  logoPath: string
  email: string
  primaryPhone: string
  secondaryPhone: string
  category: string
  stream: number
}

export const emptySchool: SchoolInformation = {
  name: '',
  address: '',
  logoPath: '',
  email: '',
  primaryPhone: '',
  secondaryPhone: '',
  category: '',
  stream: 1,
}

export function SchoolProfileSettings() {
  const queryClient = useQueryClient()

  const [form, setForm] = useState<SchoolInformation>(emptySchool)
  const [logoPreview, setLogoPreview] = useState<string | null>(null)
  const [logoLoading, setLogoLoading] = useState(false)

  // Load school information.
  const {
    data: school,
    isLoading,
    isError,
    error,
  } = useQuery({
    queryKey: ['school-information'],
    queryFn: GetSchoolInformation,
  })

  // Populate form when data is loaded.
  // useEffect(() => {
  //   if (school) {
  //     setForm({
  //       name: school.name ?? '',
  //       address: school.address ?? '',
  //       logoPath: school.logoPath ?? '',
  //       email: school.email ?? '',
  //       primaryPhone: school.primaryPhone ?? '',
  //       secondaryPhone: school.secondaryPhone ?? '',
  //       category: school.category ?? '',
  //       stream: school.stream ?? 1,
  //     })
  //   }
  // }, [school])

  useEffect(() => {
    if (!school) return

    let cancelled = false

    const loadSchoolInformation = async () => {
      setForm({
        name: school.name ?? '',
        address: school.address ?? '',
        logoPath: school.logoPath ?? '',
        email: school.email ?? '',
        primaryPhone: school.primaryPhone ?? '',
        secondaryPhone: school.secondaryPhone ?? '',
        category: school.category ?? '',
        stream: school.stream ?? 1,
      })

      if (!school.logoPath) {
        setLogoPreview(null)
        return
      }

      try {
        const preview = await GetSchoolLogoDataURL(school.logoPath)

        if (!cancelled) {
          setLogoPreview(preview)
        }
      } catch (error) {
        console.error('Failed to load saved school logo:', error)

        if (!cancelled) {
          setLogoPreview(null)
        }
      }
    }

    loadSchoolInformation()

    return () => {
      cancelled = true
    }
  }, [school])

  // Save school information.
  const updateMutation = useMutation({
    mutationFn: UpdateSchoolInformation,
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: ['school-information'],
      })
      setLogoLoading(false)
      setLogoPreview(null)
    },
  })

  function updateField<K extends keyof SchoolInformation>(field: K,  value: SchoolInformation[K]) {
    setForm((previous) => ({
      ...previous,
      [field]: value,
    }))
  }

  function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()

    updateMutation.mutate({
      name: form.name.trim(),
      address: form.address.trim(),
      logoPath: form.logoPath,
      email: form.email.trim(),
      primaryPhone: form.primaryPhone.trim(),
      secondaryPhone: form.secondaryPhone.trim(),
      category: form.category.trim(),
      stream: Number(form.stream),
    })
  }

  const handleSelectLogo = async () => {
    setLogoLoading(true)

    try {
      const selectedPath = await SelectSchoolLogo()

      // User cancelled the file picker.
      if (!selectedPath) return

      // Generate an image preview.
      const preview = await GetSchoolLogoDataURL(selectedPath)

      // Update the existing form state.
      updateField('logoPath', selectedPath)

      // Update the image preview.
      setLogoPreview(preview)

    } catch (error) {
      console.error('Failed to select school logo:', error)
    } finally {
      setLogoLoading(false)
    }
  }


  if (isLoading) {
    return (
      <div className="flex min-h-40 items-center justify-center">
        <p className="text-sm text-muted-foreground">
          Loading school information...
        </p>
      </div>
    )
  }

  if (isError) {
    return (
      <div className="rounded-lg border border-destructive/30 bg-destructive/5 p-4">
        <p className="text-sm font-medium text-destructive">
          Unable to load school information.
        </p>
        <p className="mt-1 text-xs text-muted-foreground">
          {error instanceof Error ? error.message : 'An unexpected error occurred.'}
        </p>
      </div>
    )
  }

  return (
    <form onSubmit={handleSubmit} className="max-w-3xl space-y-8">

      {/* School logo */}
      <section className="space-y-4">
        <div>
          <h3 className="text-sm font-semibold">School Logo</h3>
          <p className="text-xs text-muted-foreground">
            Upload your school's official logo.
          </p>
        </div>

        <div className="flex flex-col gap-5 rounded-lg border p-5 sm:flex-row sm:items-center">
          <div className="flex size-28 shrink-0 items-center justify-center overflow-hidden rounded-lg border bg-neutral-100/55">
            {logoPreview ? (
              <img
                src={logoPreview}
                alt="School logo"
                className="size-full object-contain"
              />
            ) : (
              <Building2 className="size-10 text-muted-foreground/40" />
            )}
          </div>

          <div className="space-y-3">
            <div>
              <p className="text-sm font-medium">
                School Logo
              </p>
              <p className="mt-1 text-xs text-muted-foreground">
                PNG, JPG or JPEG. Preferably a square image.
              </p>
            </div>

            <div className="flex flex-wrap gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={logoLoading}
                onClick={handleSelectLogo}
              >
                <ImagePlus className="mr-2 size-4" />
                Change Logo
              </Button>

              {/* {form.logoPath && (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  className="text-destructive hover:text-destructive"
                >
                  <Trash2 className="mr-2 size-4" />
                  Remove Logo
                </Button>
              )} */}

              {form.logoPath && (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  className="text-destructive hover:text-destructive"
                  onClick={() => {
                    updateField('logoPath', '')
                    setLogoPreview(null)
                  }}
                >
                  <Trash2 className="mr-2 size-4" />
                  Remove Logo
                </Button>
              )}
            </div>
          </div>
        </div>
      </section>

      {/* Basic information */}
      <section className="space-y-4">
        <div>
          <h3 className="text-sm font-semibold">Basic Information</h3>
          <p className="text-xs text-muted-foreground">
            Your school's name and general information.
          </p>
        </div>

        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-2 sm:col-span-2">
            <Label htmlFor="school-name">School Name</Label>
            <Input
              id="school-name"
              value={form.name}
              onChange={(e) => updateField('name', e.target.value)}
              placeholder="Enter school name"
              required
              className='border-gray-500'
            />
          </div>

          <div className="space-y-2 sm:col-span-2">
            <Label htmlFor="school-address">School Address</Label>
            <Textarea
              id="school-address"
              value={form.address}
              onChange={(e) => updateField('address', e.target.value)}
              placeholder="Enter school address"
              rows={3}
              className='border-gray-500'
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="school-category">School Category</Label>
            <Input
              id="school-category"
              value={form.category}
              onChange={(e) => updateField('category', e.target.value)}
              placeholder="Enter school category"
              className='border-gray-500'
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="school-stream">Number of Streams</Label>
            <Input
              id="school-stream"
              type="number"
              min={1}
              value={form.stream}
              className='border-gray-500'
              onChange={(e) =>
                updateField('stream', Number(e.target.value))
              }
            />
          </div>
        </div>
      </section>

      {/* Contact information */}
      <section className="space-y-4">
        <div>
          <h3 className="text-sm font-semibold">Contact Information</h3>
          <p className="text-xs text-muted-foreground">
            Contact details used for school communication.
          </p>
        </div>

        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-2 sm:col-span-2">
            <Label htmlFor="school-email">Email Address</Label>
            <Input
              id="school-email"
              type="email"
              value={form.email}
              onChange={(e) => updateField('email', e.target.value)}
              placeholder="school@example.com"
              className='border-gray-500'
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="primary-phone">Primary Phone</Label>
            <Input
              id="primary-phone"
              value={form.primaryPhone}
              onChange={(e) => updateField('primaryPhone', e.target.value)}
              placeholder="Primary contact number"
              className='border-gray-500'
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="secondary-phone">Secondary Phone</Label>
            <Input
              id="secondary-phone"
              value={form.secondaryPhone}
              onChange={(e) => updateField('secondaryPhone', e.target.value)}
              placeholder="Optional contact number"
              className='border-gray-500'
            />
          </div>
        </div>
      </section>

      {/* Save actions */}
      <div className="flex items-center justify-between border-t pt-5">
        <div>
          {updateMutation.isSuccess && (
            <p className="text-xs text-green-600">
              School information saved successfully.
            </p>
          )}

          {updateMutation.isError && (
            <p className="text-xs text-destructive">
              {updateMutation.error instanceof Error
                ? updateMutation.error.message
                : 'Unable to save school information.'}
            </p>
          )}
        </div>

        <Button
          type="submit"
          disabled={updateMutation.isPending}
        >
          {updateMutation.isPending ? 'Saving...' : 'Save Changes'}
        </Button>
      </div>
    </form>
  )
}
