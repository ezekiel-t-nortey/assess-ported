// import { StrictMode } from 'react'
// import { createRoot } from 'react-dom/client'
// import { RouterProvider } from '@tanstack/react-router'

// import { TooltipProvider } from '@/components/ui/tooltip'
// import { Toaster } from '@/components/ui/sonner'
// import { router } from '@/routes'
// import './index.css'

// createRoot(document.getElementById('root')!).render(
//   <StrictMode>
//     <TooltipProvider>
//       <RouterProvider router={router} />
//       <Toaster position="top-center" richColors duration={3000} />
//     </TooltipProvider>
//   </StrictMode>,
// )

// import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { RouterProvider } from '@tanstack/react-router'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { TooltipProvider } from '@/components/ui/tooltip'
import { Toaster } from '@/components/ui/sonner'
import { router } from '@/routes'
import { useSystemTheme } from '@/hooks/useSystemTheme'
import './index.css'


const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
})


function AppRoot() {
  useSystemTheme()

  return (
    <QueryClientProvider client={queryClient}>
      <TooltipProvider>
        <RouterProvider router={router} />
        <Toaster position="top-right" richColors />
      </TooltipProvider>
    </QueryClientProvider>
  )
}

createRoot(document.getElementById('root')!).render(
  // <StrictMode>
    <AppRoot />
  // </StrictMode>,
)
