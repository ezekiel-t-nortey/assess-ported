import { OnboardSchool } from "../../wailsjs/go/api/AssessAPI";
import type { domain } from "../../wailsjs/go/models";

export async function initApp(): Promise<domain.OnboardingResult> {
  // You can add any initialization logic here if needed
  console.log('App initialized');
  return await OnboardSchool()

}
