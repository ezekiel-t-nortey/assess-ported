import { GetDashboardData, GetAcademicPerformance } from '../../wailsjs/go/api/AssessAPI'




export const getDashboardData = async () => {
  return await GetDashboardData()
}


export const getAcademicPerformance = async () => {
  return GetAcademicPerformance()
}
