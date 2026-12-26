// import {
//     createContext,
//     useCallback,
//     useContext,
//     useEffect,
//     useState,
//     type ReactNode,
//   } from "react";

//   import {
//     checkAuthentication,
//     checkPasswordSetup,
//     createPassword,
//     login as authenticate,
//     logout as endSession,
//   } from "@/api/auth";

//   type AuthStatus = "checking" | "setup" | "login" | "app";

//   interface AuthContextValue {
//     logout: () => Promise<void>;
//   }

//   const AuthContext = createContext<AuthContextValue | null>(null);

//   export function useAuth(): AuthContextValue {
//     const context = useContext(AuthContext);

//     if (!context) {
//       throw new Error("useAuth must be used inside AuthGate");
//     }

//     return context;
//   }

//   interface AuthGateProps {
//     children: ReactNode;
//   }

//   export default function AuthGate({ children }: AuthGateProps) {
//     const [status, setStatus] = useState<AuthStatus>("checking");
//     const [initializationError, setInitializationError] = useState("");

//     const [password, setPassword] = useState("");
//     const [confirmPassword, setConfirmPassword] = useState("");

//     const [showPassword, setShowPassword] = useState(false);
//     const [loading, setLoading] = useState(false);
//     const [error, setError] = useState("");

//     // Determine which screen to display when Assess starts.
//     useEffect(() => {
//       let cancelled = false;

//       async function initializeAuthentication() {
//         try {
//           const passwordIsSet = await checkPasswordSetup();

//           if (cancelled) return;

//           if (!passwordIsSet) {
//             setStatus("setup");
//             return;
//           }

//           const authenticated = await checkAuthentication();

//           if (cancelled) return;

//           setStatus(authenticated ? "app" : "login");
//         } catch (err) {
//           if (cancelled) return;

//           console.error("Authentication initialization failed:", err);

//           setInitializationError(
//             "Assess could not initialize authentication. Please restart the application.",
//           );
//         }
//       }

//       void initializeAuthentication();

//       return () => {
//         cancelled = true;
//       };
//     }, []);

//     // Create the initial password.
//     async function handleCreatePassword(
//       event: React.FormEvent<HTMLFormElement>,
//     ) {
//       event.preventDefault();
//       setError("");

//       if (password.length < 8) {
//         setError("Your password must contain at least 8 characters.");
//         return;
//       }

//       if (password !== confirmPassword) {
//         setError("The passwords do not match.");
//         return;
//       }

//       setLoading(true);

//       try {
//         await createPassword(password);

//         setPassword("");
//         setConfirmPassword("");
//         setStatus("app");
//       } catch (err) {
//         console.error("Password setup failed:", err);

//         setError(
//           typeof err === "string"
//             ? err
//             : "Unable to create your password. Please try again.",
//         );
//       } finally {
//         setLoading(false);
//       }
//     }

//     // Authenticate an existing user.
//     async function handleLogin(event: React.FormEvent<HTMLFormElement>) {
//       event.preventDefault();
//       setError("");
//       setLoading(true);

//       try {
//         await authenticate(password);

//         setPassword("");
//         setStatus("app");
//       } catch {
//         setError("Incorrect password. Please try again.");
//       } finally {
//         setLoading(false);
//       }
//     }

//     // End the current authenticated session.
//     const handleLogout = useCallback(async () => {
//       setError("");
//       setLoading(true);

//       try {
//         await endSession();

//         setPassword("");
//         setConfirmPassword("");
//         setStatus("login");
//       } catch (err) {
//         console.error("Logout failed:", err);
//         setError("Unable to log out. Please try again.");
//       } finally {
//         setLoading(false);
//       }
//     }, []);

//     // Display an error if authentication cannot initialize.
//     if (initializationError) {
//       return (
//         <div className="flex min-h-screen items-center justify-center bg-background p-6">
//           <div className="w-full max-w-md rounded-xl border bg-card p-8 shadow-sm">
//             <h1 className="text-xl font-semibold">
//               Authentication unavailable
//             </h1>

//             <p className="mt-3 text-sm text-muted-foreground">
//               {initializationError}
//             </p>
//           </div>
//         </div>
//       );
//     }

//     // Prevent the application from appearing before authentication is checked.
//     if (status === "checking") {
//       return (
//         <div className="flex min-h-screen items-center justify-center bg-background">
//           <p className="text-sm text-muted-foreground">
//             Loading Assess...
//           </p>
//         </div>
//       );
//     }

//     // Show the existing application after authentication.
//     if (status === "app") {
//       return (
//         <AuthContext.Provider value={{ logout: handleLogout }}>
//           {children}
//         </AuthContext.Provider>
//       );
//     }

//     const isSetup = status === "setup";

//     return (
//       <div className="flex min-h-screen items-center justify-center bg-background px-4 py-8">
//         <div className="w-full max-w-md">
//           {/* Application branding */}
//           <div className="mb-8 text-center">
//             <div className="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-primary text-xl font-bold text-primary-foreground">
//               A
//             </div>

//             <h1 className="text-3xl font-bold tracking-tight">
//               Assess
//             </h1>

//             <p className="mt-2 text-sm text-muted-foreground">
//               School Assessment Management
//             </p>
//           </div>

//           {/* Authentication form */}
//           <div className="rounded-2xl border bg-card p-6 shadow-sm sm:p-8">
//             <div className="mb-6">
//               <h2 className="text-xl font-semibold">
//                 {isSetup ? "Create your password" : "Welcome back"}
//               </h2>

//               <p className="mt-2 text-sm text-muted-foreground">
//                 {isSetup
//                   ? "Set a password to protect access to your school data."
//                   : "Enter your password to continue to Assess."}
//               </p>
//             </div>

//             <form
//               onSubmit={
//                 isSetup ? handleCreatePassword : handleLogin
//               }
//               className="space-y-5"
//             >
//               {/* Password */}
//               <div className="space-y-2">
//                 <label
//                   htmlFor="password"
//                   className="text-sm font-medium"
//                 >
//                   Password
//                 </label>

//                 <input
//                   id="password"
//                   type={showPassword ? "text" : "password"}
//                   value={password}
//                   onChange={(event) => setPassword(event.target.value)}
//                   placeholder={
//                     isSetup
//                       ? "Create a strong password"
//                       : "Enter your password"
//                   }
//                   autoComplete={
//                     isSetup ? "new-password" : "current-password"
//                   }
//                   required
//                   disabled={loading}
//                   autoFocus
//                   className="w-full rounded-lg border bg-background px-3 py-2.5 text-sm outline-none transition focus-visible:ring-2 focus-visible:ring-ring"
//                 />

//                 {isSetup && (
//                   <p className="text-xs text-muted-foreground">
//                     Use at least 8 characters.
//                   </p>
//                 )}
//               </div>

//               {/* Confirm password during first setup */}
//               {isSetup && (
//                 <div className="space-y-2">
//                   <label
//                     htmlFor="confirm-password"
//                     className="text-sm font-medium"
//                   >
//                     Confirm password
//                   </label>

//                   <input
//                     id="confirm-password"
//                     type={showPassword ? "text" : "password"}
//                     value={confirmPassword}
//                     onChange={(event) =>
//                       setConfirmPassword(event.target.value)
//                     }
//                     placeholder="Enter your password again"
//                     autoComplete="new-password"
//                     required
//                     disabled={loading}
//                     className="w-full rounded-lg border bg-background px-3 py-2.5 text-sm outline-none transition focus-visible:ring-2 focus-visible:ring-ring"
//                   />
//                 </div>
//               )}

//               {/* Show/hide password */}
//               <label className="flex cursor-pointer items-center gap-2 text-sm text-muted-foreground">
//                 <input
//                   type="checkbox"
//                   checked={showPassword}
//                   onChange={(event) =>
//                     setShowPassword(event.target.checked)
//                   }
//                   disabled={loading}
//                 />

//                 Show password
//               </label>

//               {/* Error message */}
//               {error && (
//                 <div
//                   role="alert"
//                   className="rounded-lg border border-destructive/30 bg-destructive/10 px-3 py-2.5 text-sm text-destructive"
//                 >
//                   {error}
//                 </div>
//               )}

//               {/* Submit */}
//               <button
//                 type="submit"
//                 disabled={loading}
//                 className="w-full rounded-lg bg-primary px-4 py-2.5 text-sm font-medium text-primary-foreground transition hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-60"
//               >
//                 {loading
//                   ? "Please wait..."
//                   : isSetup
//                     ? "Create password"
//                     : "Log in"}
//               </button>
//             </form>
//           </div>

//           <p className="mt-6 text-center text-xs text-muted-foreground">
//             Your password is stored locally. No internet connection
//             is required to log in.
//           </p>
//         </div>
//       </div>
//     );
//   }




import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from 'react'

import {
  checkPasswordSetup,
  logout as endSession,
} from '@/api/auth'

import WelcomePage from '@/pages/WelcomePage'
import LoginDialog from './LoginDialog'
import { SettingsDialog } from '@/components/settings/SettingsDialog'
// import type { SchoolInformation } from '../settings/SchoolProfileSettings'
import { useSchoolInformation } from '@/queries/storeQueries'
import { GetSchoolLogoDataURL, } from "../../../wailsjs/go/main/App";
import type { api } from '../../../wailsjs/go/models'

type InstallationStatus = 'checking' | 'new' | 'existing' | 'error'

interface AuthContextValue {
  logout: () => Promise<void>
  schoolData: api.SchoolInformation | undefined
  schoolDataLoading: boolean
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext)

  if (!context) {
    throw new Error('useAuth must be used inside AuthGate')
  }

  return context
}

interface AuthGateProps {
  // schoolData?: api.SchoolInformation
  children: ReactNode
}

export default function AuthGate({ children }: AuthGateProps) {
  const [installationStatus, setInstallationStatus] = useState<InstallationStatus>('checking')

  const [authenticated, setAuthenticated] = useState(false)

  const [loginOpen, setLoginOpen] = useState(false)
  const [settingsOpen, setSettingsOpen] = useState(false)

  const {
    data: schoolInformation,
    isLoading: schoolDataLoading,
  } = useSchoolInformation()

  const [schoolData, setSchoolData] = useState<api.SchoolInformation | undefined>()




  const [error, setError] = useState('')

  // Detect whether Assess has been initialized before.
  useEffect(() => {
    let cancelled = false

    async function initialize() {
      try {
        const passwordIsSet = await checkPasswordSetup()

        if (cancelled) return

        setInstallationStatus(
          passwordIsSet ? 'existing' : 'new',
        )

        // if(schoolData){
        //   const preview = await GetSchoolLogoDataURL(schoolData?.logoPath)
        //   schoolData.logoPath = preview
        // }

      } catch (err) {
        console.error('Application initialization failed:', err)

        if (!cancelled) {
          setError(
            'Assess could not determine the installation status.',
          )

          setInstallationStatus('error')
        }
      }
    }

    void initialize()

    return () => {
      cancelled = true
    }
  }, [])

  useEffect(() => {
    let cancelled = false

    async function loadSchoolData() {
      if (!schoolInformation) {
        setSchoolData(undefined)
        return
      }

      try {
        let logoData = schoolInformation.logoPath

        if (logoData) {
          logoData = await GetSchoolLogoDataURL(logoData)
        }

        if (!cancelled) {
          setSchoolData({
            ...schoolInformation,
            logoPath: logoData,
          })
        }
      } catch (error) {
        console.error("Failed to load school logo:", error)

        if (!cancelled) {
          setSchoolData(schoolInformation)
        }
      }
    }

    void loadSchoolData()

    return () => {
      cancelled = true
    }
  }, [schoolInformation])

  // Called after successful login.
  function handleLoginSuccess() {
    setAuthenticated(true)
  }

  // Handle logout.
  const handleLogout = useCallback(async () => {
    try {
      await endSession()
      setAuthenticated(false)
      setLoginOpen(false)
    } catch (err) {
      console.error('Logout failed:', err)
      throw err
    }
  }, [])



  const authContextValue: AuthContextValue = {
    logout: handleLogout,
    schoolData,
    schoolDataLoading,
  }

  // Initial loading state.
  if (installationStatus === 'checking') {
    return (
      <div className="flex h-screen items-center justify-center bg-background">
        <p className="text-sm text-muted-foreground">
          Loading Assess...
        </p>
      </div>
    )
  }

  // Initialization error.
  if (installationStatus === 'error') {
    return (
      <div className="flex h-screen items-center justify-center bg-background p-6">
        <div className="max-w-md rounded-xl border bg-card p-6">
          <h2 className="text-lg font-semibold">
            Initialization failed
          </h2>

          <p className="mt-2 text-sm text-muted-foreground">
            {error}
          </p>
        </div>
      </div>
    )
  }

  // Show the authenticated application.
  // if (authenticated) {
  //   return (
  //     <AuthContext.Provider value={{ logout: handleLogout}}>
  //       {children}
  //     </AuthContext.Provider>
  //   )
  // }

  // Welcome screen and authentication dialogs.
  // return (
  //   <>
  //     <WelcomePage
  //       isExistingInstallation={installationStatus === 'existing'}
  //       onLogin={() => setLoginOpen(true)}
  //       onGetStarted={() => {
  //         // School onboarding will be connected in the next stage.
  //         console.log('Starting school onboarding...')
  //       }}
  //       onOpenSettings={() => setSettingsOpen(true)}
  //     />

  //     <LoginDialog
  //       open={loginOpen}
  //       onOpenChange={setLoginOpen}
  //       onSuccess={handleLoginSuccess}
  //     />

  //     <SettingsDialog
  //       open={settingsOpen}
  //       onOpenChange={setSettingsOpen}
  //     />
  //   </>
  // )


  return (
    <AuthContext.Provider value={authContextValue}>
      {authenticated ? (
        children
      ) : (
        <>
          <WelcomePage
            isExistingInstallation={installationStatus === "existing"}
            onLogin={() => setLoginOpen(true)}
            onGetStarted={() => {
              console.log("Starting school onboarding...")
            }}
            onOpenSettings={() => setSettingsOpen(true)}
          />

          <LoginDialog
            open={loginOpen}
            onOpenChange={setLoginOpen}
            onSuccess={handleLoginSuccess}
          />

          <SettingsDialog
            open={settingsOpen}
            onOpenChange={setSettingsOpen}
          />
        </>
      )}
    </AuthContext.Provider>
  )
}
