// import { useContext } from "react"
import {
    ArrowRight,
    BookOpen,
    // GraduationCap,]\
    Users,
    ClipboardCheck,
    ChartNoAxesCombined,
    Presentation,
    FileSpreadsheet,
    CheckCircle2,
    Settings,
    School,
  } from "lucide-react"

  import { Button } from "@/components/ui/button"
  import assessLogo from "../assets/images/assess-icon-32.png"
  import appicon from "../assets/images/appicon.png"
import { useAuth } from "@/components/auth/AuthGate"

  interface WelcomePageProps {
    isExistingInstallation: boolean
    onLogin: () => void
    onGetStarted: () => void
    onOpenSettings: () => void
  }

  const features = [
    {
      icon: Users,
      title: "Student Management",
      description: "Manage student records and class information.",
    },
    {
      icon: ClipboardCheck,
      title: "SBA Management",
      description: "Record and manage continuous assessments.",
    },
    {
      icon: ChartNoAxesCombined,
      title: "Results Management",
      description: "Calculate, review and manage academic results.",
    },
    {
      icon: Presentation,
      title: "Teacher Management",
      description: "Organise teachers and academic assignments.",
    },
    {
      icon: BookOpen,
      title: "Performance Analytics",
      description: "Understand student and class performance.",
    },
    {
      icon: FileSpreadsheet,
      title: "Google Sheets Integration",
      description: "Keep your school data synchronised.",
    },
  ]

  export default function WelcomePage({
    isExistingInstallation,
    onLogin,
    onGetStarted,
    onOpenSettings,
  }: WelcomePageProps) {

    const { schoolData } = useAuth()


    return (
      <main className="relative flex min-h-screen flex-col overflow-hidden bg-background">
        {/* Background decoration */}
        <div className="pointer-events-none absolute -right-40 -top-40 h-125 w-125 rounded-full bg-primary/5 blur-3xl" />
        <div className="pointer-events-none absolute -bottom-40 -left-40 h-100 w-100 rounded-full bg-blue-500/5 blur-3xl" />

        {/* Main content */}
        <div className="relative mx-auto flex w-full max-w-7xl flex-1 flex-col px-8 py-8 lg:px-14">
          {/* Brand */}
          <header className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              <div className="flex h-11 w-11 items-center justify-center rounded-xl bg-primary text-primary-foreground">
                {/* <GraduationCap className="h-6 w-6" /> */}
                <img src={assessLogo} alt="" />
              </div>

              <div>
                <h2 className="text-xl font-bold tracking-tight">
                  Assess
                </h2>
                {/* <p className="text-xs text-muted-foreground">
                  School Assessment Management
                </p> */}
              </div>
            </div>

            <Button
              variant="outline"
              size="sm"
              onClick={onOpenSettings}
            >
              <Settings className="mr-2 h-4 w-4" />
              Settings
            </Button>
          </header>

          {/* Hero section */}
          <section className="grid flex-1 items-center gap-12 py-12 lg:grid-cols-2">
            {/* Left content */}
            <div className="max-w-xl">
              <div className="mb-6 inline-flex items-center gap-2 rounded-full border bg-primary/5 px-3 py-1.5 text-sm text-primary">
                <School className="h-4 w-4" />
                <span>Academic management made simpler</span>
              </div>

              <h1 className="text-4xl font-bold leading-tight tracking-tight sm:text-5xl lg:text-6xl">
                {isExistingInstallation ? (
                  <>
                    Welcome back to{" "}
                    <span className="text-primary">Assess.</span>
                  </>
                ) : (
                  <>
                    Welcome to{" "}
                    <span className="text-primary">Assess.</span>
                  </>
                )}
              </h1>

              <p className="mt-6 max-w-lg text-lg leading-8 text-muted-foreground">
                {isExistingInstallation
                  ? ""
                  : "A simpler way to manage students, assessments, teachers and academic results â€” all in one place."}
              </p>

              <div className="mt-8 space-y-4">
                {[
                  "Manage students and academic records",
                  "Record SBA assessments and examination results",
                  "Monitor academic performance",
                  "Keep your school data organised",
                ].map((item) => (
                  <div key={item} className="flex items-center gap-3">
                    <CheckCircle2 className="h-5 w-5 shrink-0 text-primary" />
                    <span className="text-sm text-muted-foreground">
                      {item}
                    </span>
                  </div>
                ))}
              </div>

              {/* Actions */}
              <div className="mt-10 flex flex-wrap items-center gap-3">
                {isExistingInstallation ? (
                  <Button size="lg" onClick={onLogin}>
                    Login to Assess
                    <ArrowRight className="ml-2 h-4 w-4" />
                  </Button>
                ) : (
                  <Button size="lg" onClick={onGetStarted}>
                    Get Started
                    <ArrowRight className="ml-2 h-4 w-4" />
                  </Button>
                )}
              </div>

              {/* <p className="mt-5 text-xs text-muted-foreground">
                Secure, reliable and designed for your school's academic needs.
              </p> */}
            </div>

            {/* Right illustration */}
            <div className="relative hidden items-center justify-center lg:flex">
              <div className="relative flex aspect-square w-full max-w-120 items-center justify-center rounded-[2.5rem] border bg-linear-to-br from-primary/5 via-background to-blue-500/10">
                {/* Decorative circles */}
                <div className="absolute h-72 w-72 rounded-full border border-primary/10" />
                <div className="absolute h-56 w-56 rounded-full border border-primary/10" />

                {/* Main illustration */}
                <div className="relative flex h-52 w-52 items-center justify-center rounded-[2rem] transparent text-primary-foreground">
                  {/* <GraduationCap className="h-28 w-28" /> */}
                  <img src={schoolData ? schoolData.logoPath :  appicon} alt="" className="h-28 w-28" />
                </div>

                {/* Floating cards */}
                <div className="absolute left-5 top-20 flex items-center gap-3 rounded-xl border bg-background p-4 shadow-lg">
                  <div className="rounded-lg bg-blue-500/10 p-2 text-blue-600">
                    <Users className="h-5 w-5" />
                  </div>
                  <div>
                    <p className="text-sm font-semibold">Students</p>
                    <p className="text-xs text-muted-foreground">
                      Student records
                    </p>
                  </div>
                </div>

                <div className="absolute bottom-24 right-4 flex items-center gap-3 rounded-xl border bg-background p-4 shadow-lg">
                  <div className="rounded-lg bg-green-500/10 p-2 text-green-600">
                    <ClipboardCheck className="h-5 w-5" />
                  </div>
                  <div>
                    <p className="text-sm font-semibold">Assessments</p>
                    <p className="text-xs text-muted-foreground">
                      Academic progress
                    </p>
                  </div>
                </div>

                <div className="absolute bottom-8 left-12 rounded-xl border bg-background p-3 shadow-lg">
                  <div className="flex items-center gap-2">
                    <ChartNoAxesCombined className="h-5 w-5 text-primary" />
                    <span className="text-sm font-semibold">
                      Performance insights
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </section>

          {/* Features */}
          <section className="border-t pt-8">
            <div className="mb-5">
              <h3 className="text-sm font-semibold">
                Everything your school needs
              </h3>
              <p className="mt-1 text-sm text-muted-foreground">
                The essential tools for managing your school's academic activities.
              </p>
            </div>

            <div className="grid grid-cols-2 gap-4 md:grid-cols-3 lg:grid-cols-6">
              {features.map((feature) => {
                const Icon = feature.icon

                return (
                  <div
                    key={feature.title}
                    className="rounded-xl border bg-card p-4 transition-colors hover:bg-muted/50"
                  >
                    <Icon className="mb-3 h-5 w-5 text-primary" />

                    <h4 className="text-sm font-semibold">
                      {feature.title}
                    </h4>

                    <p className="mt-1 text-xs leading-relaxed text-muted-foreground">
                      {feature.description}
                    </p>
                  </div>
                )
              })}
            </div>
          </section>

          {/* Footer */}
          <footer className="flex items-center justify-between py-6 text-xs text-muted-foreground">
            <span>Â© {new Date().getFullYear()} Assess</span>
            <span>School Assessment Management System</span>
          </footer>
        </div>
      </main>
    )
  }



// import {
//     ArrowRight,
//     Play,
//     Settings,
//     CheckCircle2,
//     Users,
//     ClipboardCheck,
//     ChartNoAxesCombined,
//     Presentation,
//     PieChart,
//     FileSpreadsheet,
//   } from "lucide-react"

//   import { Button } from "@/components/ui/button"
//   import welcomeStudents from "@/assets/images/Smiling Students in Blue Uniforms.png"

//   interface WelcomePageProps {
//     isExistingInstallation: boolean
//     onLogin: () => void
//     onGetStarted: () => void
//     onOpenSettings: () => void
//   }

//   const benefits = [
//     "Manage students and classes",
//     "Conduct SBA and record results",
//     "Track academic performance",
//     "Get valuable insights",
//   ]

//   const features = [
//     {
//       title: "Student",
//       subtitle: "Management",
//       icon: Users,
//       color: "text-blue-500",
//       background: "bg-blue-50/70",
//     },
//     {
//       title: "SBA",
//       subtitle: "Management",
//       icon: ClipboardCheck,
//       color: "text-violet-500",
//       background: "bg-violet-50/70",
//     },
//     {
//       title: "Results",
//       subtitle: "Management",
//       icon: ChartNoAxesCombined,
//       color: "text-emerald-500",
//       background: "bg-emerald-50/70",
//     },
//     {
//       title: "Teacher",
//       subtitle: "Management",
//       icon: Presentation,
//       color: "text-amber-500",
//       background: "bg-amber-50/70",
//     },
//     {
//       title: "Performance",
//       subtitle: "Analytics",
//       icon: PieChart,
//       color: "text-purple-500",
//       background: "bg-indigo-50/70",
//     },
//     {
//       title: "Google Sheets",
//       subtitle: "Integration",
//       icon: FileSpreadsheet,
//       color: "text-green-500",
//       background: "bg-green-50/70",
//     },
//   ]

//   export default function WelcomePage({
//     isExistingInstallation,
//     onLogin,
//     onGetStarted,
//     onOpenSettings,
//   }: WelcomePageProps) {
//     return (
//       <main className="relative flex min-h-screen flex-col overflow-hidden bg-white text-slate-900">
//         {/* Main welcome content */}
//         <div className="relative z-10 flex flex-1 flex-col px-8 pt-8 lg:px-12">
//           <section className="grid flex-1 grid-cols-1 items-center gap-8 lg:grid-cols-[0.95fr_1.05fr]">

//             {/* Left section */}
//             <div className="relative z-10 flex flex-col justify-center py-8">
//               {/* Branding */}
//               <div className="mb-10 flex items-center gap-4">
//                 <div className="flex h-20 w-20 items-center justify-center rounded-2xl bg-blue-50">
//                   <GraduationCapLogo />
//                 </div>

//                 <div>
//                   <h1 className="text-5xl font-bold tracking-tight text-blue-950">
//                     Assess
//                   </h1>
//                   <p className="mt-1 text-lg italic tracking-wide text-slate-500">
//                     Learn <span className="mx-1">â€¢</span> Assess
//                     <span className="mx-1">â€¢</span> Excel
//                   </p>
//                 </div>
//               </div>

//               {/* Heading */}
//               <h2 className="text-4xl font-bold leading-tight tracking-tight text-blue-950 xl:text-5xl">
//                 {isExistingInstallation ? (
//                   <>
//                     Welcome back to{" "}
//                     <span className="text-blue-600">Assess!</span>
//                   </>
//                 ) : (
//                   <>
//                     Welcome to{" "}
//                     <span className="text-blue-600">Assess!</span>
//                   </>
//                 )}
//               </h2>

//               <p className="mt-4 max-w-xl text-xl leading-relaxed text-slate-600">
//                 A complete solution for school assessment and academic
//                 performance management.
//               </p>

//               {/* Benefits */}
//               <div className="mt-7 space-y-3">
//                 {benefits.map((benefit) => (
//                   <div key={benefit} className="flex items-center gap-4">
//                     <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-green-500 text-white">
//                       <CheckCircle2 className="h-5 w-5" />
//                     </div>

//                     <span className="text-lg font-medium text-blue-950">
//                       {benefit}
//                     </span>
//                   </div>
//                 ))}
//               </div>

//               {/* Action buttons */}
//               <div className="mt-8 flex flex-wrap items-center gap-5">
//                 {isExistingInstallation ? (
//                   <Button
//                     size="lg"
//                     onClick={onLogin}
//                     className="h-16 rounded-full bg-blue-600 px-9 text-lg font-semibold shadow-lg shadow-blue-600/20 hover:bg-blue-700"
//                   >
//                     <Play className="mr-2 h-5 w-5 fill-current" />
//                     Login
//                     <ArrowRight className="ml-3 h-5 w-5" />
//                   </Button>
//                 ) : (
//                   <Button
//                     size="lg"
//                     onClick={onGetStarted}
//                     className="h-16 rounded-full bg-blue-600 px-9 text-lg font-semibold shadow-lg shadow-blue-600/20 hover:bg-blue-700"
//                   >
//                     <Play className="mr-2 h-5 w-5 fill-current" />
//                     Get Started
//                     <ArrowRight className="ml-3 h-5 w-5" />
//                   </Button>
//                 )}

//                 <Button
//                   size="lg"
//                   variant="outline"
//                   onClick={onOpenSettings}
//                   className="h-16 rounded-full border-2 border-blue-600 px-9 text-lg font-semibold text-blue-600 hover:bg-blue-50"
//                 >
//                   <Settings className="mr-3 h-6 w-6 fill-blue-600" />
//                   Settings
//                 </Button>
//               </div>
//             </div>

//             {/* Right section - Students image */}
//             <div className="relative hidden h-full min-h-[480px] items-center justify-center lg:flex">
//               <div className="absolute inset-y-0 right-[-48px] w-[105%] overflow-hidden rounded-l-[48%] border-l-[12px] border-blue-100 shadow-[-12px_0_0_#dbeafe]">
//                 <img
//                   src={welcomeStudents}
//                   alt="Students smiling together in a classroom"
//                   className="h-full w-full object-cover object-center"
//                 />
//               </div>
//             </div>
//           </section>

//           {/* Feature cards */}
//           <section className="grid grid-cols-2 gap-3 pb-8 sm:grid-cols-3 lg:grid-cols-6">
//             {features.map((feature) => {
//               const Icon = feature.icon

//               return (
//                 <div
//                   key={feature.title}
//                   className={`flex min-h-[145px] flex-col items-center justify-center rounded-2xl border border-slate-100 p-4 text-center shadow-sm ${feature.background}`}
//                 >
//                   <Icon className={`mb-3 h-11 w-11 ${feature.color}`} />

//                   <h3 className="text-lg font-semibold leading-tight text-blue-950">
//                     {feature.title}
//                   </h3>

//                   <p className="text-lg leading-tight text-blue-950">
//                     {feature.subtitle}
//                   </p>
//                 </div>
//               )
//             })}
//           </section>

//           {/* Footer tagline */}
//           <footer className="relative flex items-center justify-center pb-8 pt-3">
//             <div className="hidden h-px w-24 bg-blue-300 sm:block" />

//             <p className="mx-6 text-center text-sm font-semibold tracking-[0.18em] text-blue-700 sm:text-lg">
//               BUILDING A BRIGHTER FUTURE TOGETHER
//             </p>

//             <div className="hidden h-px w-24 bg-blue-300 sm:block" />
//           </footer>
//         </div>

//         {/* Decorative blue footer waves */}
//         <div className="pointer-events-none absolute bottom-0 left-0 h-8 w-full bg-blue-600" />
//         <div className="pointer-events-none absolute bottom-3 left-0 h-7 w-full rounded-t-[50%] bg-blue-500" />
//       </main>
//     )
//   }

//   function GraduationCapLogo() {
//     return (
//       <div className="relative flex h-full w-full items-center justify-center">
//         <GraduationCapIcon />
//       </div>
//     )
//   }

//   function GraduationCapIcon() {
//     return (
//       <svg
//         viewBox="0 0 100 100"
//         className="h-16 w-16"
//         fill="none"
//         xmlns="http://www.w3.org/2000/svg"
//       >
//         <path
//           d="M8 35L50 15L92 35L50 55L8 35Z"
//           fill="#0755D9"
//         />
//         <path
//           d="M23 43V62C23 62 36 75 50 75C64 75 77 62 77 62V43L50 57L23 43Z"
//           fill="#F5B82E"
//         />
//         <path
//           d="M50 55V76"
//           stroke="#0755D9"
//           strokeWidth="5"
//         />
//         <path
//           d="M91 36V61"
//           stroke="#0755D9"
//           strokeWidth="4"
//           strokeLinecap="round"
//         />
//         <circle cx="91" cy="66" r="4" fill="#F5B82E" />
//       </svg>
//     )
//   }
