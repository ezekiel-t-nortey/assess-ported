
import { useState } from 'react'
import {
  Building2,
  GraduationCap,
  Wallet,
  CalendarDays,
  Settings2,
} from 'lucide-react'

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

import { Separator } from '@/components/ui/separator'
import { Button } from '@/components/ui/button'
import {SchoolProfileSettings } from './SchoolProfileSettings'

type SettingsSection =  'school'  | 'academic'  | 'finance'  | 'calendar'

interface SettingsDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

const sections = [
  {
    id: 'school' as const,
    label: 'School Profile',
    description: 'School identity and contact information',
    icon: Building2,
  },
  {
    id: 'academic' as const,
    label: 'Academic Settings',
    description: 'Terms and academic years',
    icon: GraduationCap,
  },
  {
    id: 'finance' as const,
    label: 'Fees & Finance',
    description: 'Tuition and feeding fees',
    icon: Wallet,
  },
  {
    id: 'calendar' as const,
    label: 'School Calendar',
    description: 'Attendance and school dates',
    icon: CalendarDays,
  },
]

export function SettingsDialog({
  open,
  onOpenChange,
}: SettingsDialogProps) {
  const [activeSection, setActiveSection] =
    useState<SettingsSection>('school')

  const activeItem = sections.find(
    (section) => section.id === activeSection,
  )

  return (
    <Dialog open={open} onOpenChange={onOpenChange} >
      <DialogContent
        className="flex h-[95vh] w-[80vw] max-w-none sm:max-w-none flex-col gap-0 overflow-hidden rounded-lg border bg-transparent p-0 shadow-xl backdrop-blur-lg backdrop-saturate-150 "
      >

        {/* Window header */}
        {/* <DialogHeader className="flex shrink-0 flex-row items-center justify-between border-b px-6 py-4 text-left">
          <div className="flex items-center gap-3">
            <div className="flex size-9 items-center justify-center rounded-lg bg-primary/10 text-primary">
              <Settings2 className="size-5" />
            </div>

            <div>
              <DialogTitle className="text-base">
                Settings
              </DialogTitle>

              <DialogDescription className="text-xs">
                Manage your school workspace
              </DialogDescription>
            </div>
          </div>
        </DialogHeader> */}
        <DialogHeader className="flex shrink-0 flex-row items-center border-b  px-5 py-3 text-left">
          <div className="flex items-center gap-3">
            <div className="flex size-9 items-center justify-center rounded-md bg-muted">
              <Settings2 className="size-5 text-muted-foreground" />
            </div>

            <div>
              <DialogTitle className="text-sm font-semibold">
                Settings
              </DialogTitle>

              <DialogDescription className="text-xs">
                Manage your school workspace
              </DialogDescription>
            </div>
          </div>
        </DialogHeader>

        {/* Settings body */}
        <div className="flex min-h-0 flex-1">

          {/* Sidebar */}
          <aside className="hidden w-62.5 shrink-0 border-r p-4 sm:block  backdrop-blur-2xl dark:bg-neutral-900/55">
            <p className="mb-7 px-2 text-[12px] font-semibold uppercase tracking-wider text-muted-foreground">
              Preferences
            </p>

            <nav className="space-y-1 mt-6">
              {sections.map((section) => {
                const Icon = section.icon
                const active = activeSection === section.id

                return (
                  <Button
                    key={section.id}
                    variant="ghost"
                    onClick={() => setActiveSection(section.id)}
                    className={`h-auto w-full justify-start gap-3  px-3 py-3 text-left transition-colors rounded-none ${
                      active
                        ? ' text-accent-foreground  hover:bg-accent'
                        : 'text-muted-foreground hover:bg-muted hover:text-foreground'
                    }`}
                  >
                    <span className={`block w-1 h-5 ${
                        active ? 'bg-blue-800' : 'bg-transparent'
                      }`}></span>
                    <Icon
                      className={`size-4 shrink-0 ${
                        active ? 'text-primary' : 'text-muted-foreground'
                      }`}
                    />

                    <span className="min-w-0 ">
                      <span className="block text-xs text-muted-foreground">
                        {section.label}
                      </span>
                      {/* <span
                        className={`block truncate text-[10px] ${
                          active
                            ? 'text-primary-foreground/75'
                            : 'text-muted-foreground'
                        }`}
                      >
                        {section.description}
                      </span> */}
                    </span>
                  </Button>
                )
              })}
            </nav>
          </aside>

          {/* Content */}
          <main className="flex min-w-0 flex-1 flex-col overflow-hidden   dark:bg-neutral-900/55 backdrop-blur-2xl">

            {/* Section heading */}
            <div className="shrink-0 border-b  px-7 py-6">
              <h2 className="text-xl font-semibold tracking-tight">
                {activeItem?.label}
              </h2>

              <p className="mt-1 text-sm text-muted-foreground">
                {activeItem?.description}
              </p>

              {/* Mobile section navigation */}
              <div className="mt-4 flex gap-2 overflow-x-auto sm:hidden">
                {sections.map((section) => (
                  <Button
                    key={section.id}
                    size="sm"
                    variant={
                      activeSection === section.id
                        ? 'default'
                        : 'outline'
                    }
                    onClick={() => setActiveSection(section.id)}
                    className="shrink-0"
                  >
                    {section.label}
                  </Button>
                ))}
              </div>
            </div>

            {/* Section content */}
            <div className="min-h-0 flex-1 overflow-y-auto  px-7 py-6">
              {/* {activeSection === 'school' && (
                <div>
                  <h3 className="text-sm font-semibold">
                    School Information
                  </h3>
                  <p className="mt-1 text-xs text-muted-foreground">
                    Manage your school's identity and contact details.
                  </p>
                </div>
              )} */}
              {activeSection === 'school' && (<SchoolProfileSettings />)}

              {activeSection === 'academic' && (
                <div>
                  <h3 className="text-sm font-semibold">
                    Academic Configuration
                  </h3>
                  <p className="mt-1 text-xs text-muted-foreground">
                    Configure the current academic year and term.
                  </p>
                </div>
              )}

              {activeSection === 'finance' && (
                <div>
                  <h3 className="text-sm font-semibold">
                    Fees & Finance
                  </h3>
                  <p className="mt-1 text-xs text-muted-foreground">
                    Configure school fees and financial settings.
                  </p>
                </div>
              )}

              {activeSection === 'calendar' && (
                <div>
                  <h3 className="text-sm font-semibold">
                    School Calendar
                  </h3>
                  <p className="mt-1 text-xs text-muted-foreground">
                    Manage attendance and important school dates.
                  </p>
                </div>
              )}
            </div>

            <Separator />

            {/* Footer */}
            <div className="flex shrink-0 items-center justify-between border-t bg-muted/20 px-6 py-3">
                <p className="text-xs text-muted-foreground">
                  Assess Â· School Preferences
                </p>

                <Button
                  variant="outline"
                  size="sm"
                  className="rounded-md"
                  onClick={() => onOpenChange(false)}
                >
                  Close
                </Button>
            </div>
          </main>
        </div>
      </DialogContent>
    </Dialog>
  )
}
