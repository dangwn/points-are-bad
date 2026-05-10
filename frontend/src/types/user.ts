export type SessionUser = {
  username: string,
  is_admin: boolean
}

export type AdminUser = {
  username: string,
  phone_number: string,
  points: number
}

export type AdminCreateUserPayload = {
  username: string,
  phone_number: string,
  password: string,
  is_admin: boolean
}

export type WhatsAppAuthStatus = {
  authenticated: boolean,
}

export type WhatsAppPairCode = {
  pair_code: string,
  expires_in_seconds: number,
}

export type WhatsAppPairCodeRequest = {
  phone_number: string,
}

export type AdminUsersApiResponse = {
  data: AdminUser[],
  hasMore: boolean,
  pageIndex: number
}
