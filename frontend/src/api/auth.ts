import {
    IsPasswordSet,
    SetInitialPassword,
    Login,
    Logout,
    IsAuthenticated,
  } from "../../wailsjs/go/api/AssessAPI";

  export async function checkPasswordSetup(): Promise<boolean> {
    return await IsPasswordSet();
  }

  export async function createPassword(password: string): Promise<void> {
    await SetInitialPassword(password);
  }

  export async function login(password: string): Promise<void> {
    await Login(password);
  }

  export async function logout(): Promise<void> {
    await Logout();
  }

  export async function checkAuthentication(): Promise<boolean> {
    return await IsAuthenticated();
  }
