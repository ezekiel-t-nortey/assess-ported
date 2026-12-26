import {
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
} from '@tanstack/react-router'

import App from '../App'
import DashboardPage from '../pages/DashboardPage'
import StudentsPage from '../pages/StudentsPage'
import AuthGate from '../components/auth/AuthGate'
import SBAPage from '../pages/SBAPage'
import ClassSBAPage from '../pages/ClassSBAPage'
import SBAResults from '../pages/SBAResults'
import StudentResultsPage from '@/pages/StudentResultsPage'
import ResultsPage from '@/pages/ResultsPage'
import ResultSlipsPage from '@/pages/ResultSlipsPage'
import SettingsPage from '@/pages/SettingsPage'
import { GetSchoolLogoDataURL } from '../../wailsjs/go/main/App'
import { GetSchoolInformation } from '../../wailsjs/go/api/AssessAPI'
// import type { SchoolInformation } from '@/components/settings/SchoolProfileSettings'

// Shared application layout protected by authentication
const rootRoute = createRootRoute({
  loader: async ()  => {
    let serializeImage: string | undefined = undefined

    const data = await GetSchoolInformation()

    try {

      if (data?.logoPath) {
        serializeImage = await GetSchoolLogoDataURL(data.logoPath)
        data.logoPath = serializeImage

      }

    } catch (error) {
      serializeImage = undefined
    }

    return data
  },

  component: () => {
    // const  data = resultSlipsRoute.useLoaderData()

      return(
        <AuthGate >
          <App>
            <Outlet />
          </App>
        </AuthGate>
      )
    },
  })

// Dashboard page: /
const dashboardRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  component: DashboardPage,
})

// Students page: /students
const studentsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/students',
  component: StudentsPage,
})


// SBA page: /sba
const sbaRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/sba',
  component: SBAPage,
})

const classSBARoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/sba/$className',
  component: ClassSBAPage,
})

// SBA Results page: /sba-results
const sbaResultsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/sba/$className/results',
  component: SBAResults,
})

// Class Results page: /results
const resultsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/results',
  component: ResultsPage,
})

// Individual Student Results page: /results/$studentId
const studentResultsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/results/$studentId',
  component: StudentResultsPage,
})

// Result Slips page: /results/slips
export const resultSlipsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/results/slips',
  component: ResultSlipsPageWrapper,
  // loader: async () => {
  //   let serializeImage: string | undefined = undefined

  //   const data = await GetSchoolInformation()

  //   try {

  //     if (data?.logoPath) {
  //       serializeImage = await GetSchoolLogoDataURL(data.logoPath)

  //     }

  //   } catch (error) {
  //     serializeImage = undefined
  //   }

  //   return {data, serializeImage}
  // }
})

function ResultSlipsPageWrapper() {
  // const { data, serializeImage } = resultSlipsRoute.useLoaderData()
  // console.log('ResultSlipsPageWrapper data:', data)
  // console.log('ResultSlipsPageWrapper serializeImage:', serializeImage)
  return <ResultSlipsPage/>
}

const settingsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/settings',
  component: SettingsPage,
})

// Register the routes
const routeTree = rootRoute.addChildren([
  dashboardRoute,
  studentsRoute,
  sbaRoute,
  classSBARoute,
  sbaResultsRoute,
  resultsRoute,
  studentResultsRoute,
  resultSlipsRoute,
  settingsRoute,
])

export const router = createRouter({
  routeTree,
})

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
