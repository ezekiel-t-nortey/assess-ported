import { Link} from '@tanstack/react-router'
import { useState } from 'react'
import { SettingsDialog } from '@/components/settings/SettingsDialog'

import {
  Activity,
  ChevronDown,
  ClipboardCheck,
  GraduationCap,
  LayoutDashboard,
  Settings,
  Users,
  Menu,
  Search,
  Bell,
  FileText,

} from 'lucide-react'


import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Separator } from '@/components/ui/separator'
import { Input } from '@/components/ui/input'
import type { ReactNode } from 'react'
import { useAuth } from './components/auth/AuthGate'

interface AppProps {
  children: ReactNode
}

const navigation = [
  { title: 'Dashboard', path: '/', icon: LayoutDashboard },
  { title: 'Students', path: '/students', icon: Users },
  { title: 'Results', path: '/results', icon: FileText },
  { title: 'SBA', path: '/sba', icon: ClipboardCheck },
  { title: 'Mock', path: '/mock', icon: GraduationCap },
]




function App({ children }: AppProps) {
  const { logout } = useAuth()
  const [settingsOpen, setSettingsOpen] = useState(false)

  return (

    <div className="flex h-screen w-full overflow-hidden bg-muted/30 text-foreground">
      <div className="flex h-full min-h-0 w-full flex-1 flex-col lg:flex-row">
        {/* Sidebar */}
        <aside className="hidden w-64 shrink-0 border-r bg-background lg:flex lg:flex-col">
          <div className="flex h-12 items-center gap-3 px-6">
            <div className="flex size-9 items-center justify-center rounded-xl bg-primary text-primary-foreground">
              <GraduationCap className="size-5" />
            </div>

            <div>
              <h3 className="text-lg font-bold tracking-tight">Assess</h3>
            </div>
          </div>

          <Separator />

          <div className="px-4 py-5">


            <nav className="space-y-1">
              {navigation.map((item) => {
                const Icon = item.icon

                return (
                  <Link
                    key={item.title}
                    to={item.path}
                    activeOptions={{ exact: item.path === '/' }}
                    className="flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition-colors text-muted-foreground hover:bg-muted hover:text-foreground"
                    activeProps={{
                      className:
                        'flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition-colors bg-muted text-muted-foreground ',
                    }}
                  >
                    <Icon className="size-4" />
                    <span>{item.title}</span>
                  </Link>
                )
              })}
            </nav>
          </div>

          <div className="mt-auto p-4">
            <Separator className="mb-4" />

            <button
              onClick={() => setSettingsOpen(true)}
              className="flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-sm text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
            >
              <Settings className="size-4" />
              <span>Settings</span>
            </button>

            <div className="mt-4 rounded-xl border bg-muted/40 p-4">
              <div className="mb-2 flex items-center gap-2">
                <Activity className="size-4 text-primary" />
                <span className="text-sm font-semibold">
                  System status
                </span>
              </div>

              <p className="text-xs leading-5 text-muted-foreground">
                Your school assessment workspace.
              </p>

              <Badge variant="secondary" className="mt-3">
                Demo interface
              </Badge>
            </div>
          </div>
        </aside>

        {/* Main content */}
        <main className="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden">
          {/* Header */}
          <header className="sticky top-0 z-10 flex h-12 items-center justify-between border-b bg-background/95 px-4 backdrop-blur md:px-8">
            <div className="flex items-center gap-3">
              <Button
                variant="ghost"
                size="icon"
                className="lg:hidden"
                aria-label="Open navigation"
              >
                <Menu className="size-5" />
              </Button>

              <div>
                <h2 className="text-sm font-semibold md:text-base">
                  School Dashboard
                </h2>
                {/* <p className="hidden text-xs text-muted-foreground sm:block">
                  Welcome to Assess
                </p> */}
              </div>
            </div>

            <div className="flex items-center gap-2 md:gap-3">
              <div className="relative hidden w-56 md:block">
                <Search className="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  placeholder="Search..."
                  className="h-9 pl-9"
                  aria-label="Search"
                />
              </div>

              <Button
                variant="ghost"
                size="icon"
                aria-label="Notifications"
              >
                <Bell className="size-5" />
              </Button>

              <Separator
                orientation="vertical"
                className="mx-1 hidden h-8 sm:block"
              />

              <div className="hidden text-right sm:block">
                <p className="text-sm font-medium">School Administrator</p>
                <p className="text-xs text-muted-foreground">
                  Administrator
                </p>
              </div>

              <Button
                variant="outline"
                size="sm"
                onClick={() => void logout()}
                className="gap-2"
              >
                <ChevronDown className="size-4" />
                <span>Log out</span>
              </Button>
            </div>
          </header>

          {/* Dashboard body */}
          <div className="mx-auto flex min-h-0 w-full max-w-screen-2xl flex-1 flex-col overflow-y-auto p-2 md:p-4">
            {/* Page heading */}
             {children}

          </div>
        </main>
      </div>
      <SettingsDialog
        open={settingsOpen}
        onOpenChange={setSettingsOpen}
      />
    </div>
  )
}

export default App
