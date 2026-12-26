import { GetAppSheetFiles, GetAppSettings, GetAppAcademicYears} from '../../wailsjs/go/api/AssessAPI'
import type { store } from '../../wailsjs/go/models'


export async function getAppSheetFilse (): Promise<store.DBFiles> {

    return (await GetAppSheetFiles())
  }

  export async function getAppSettings (): Promise<store.Settings> {
    return (await GetAppSettings())
  }

  export async function getAcademicYears(): Promise<string[]> {
    return await GetAppAcademicYears()
  }
