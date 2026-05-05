export type SessionUser = {
  username: string,
  is_admin: boolean
}

export type AdminUser = {
  username: string,
  email: string,
  points: number
}

export type AdminCreateUserPayload = {
  username: string,
  email: string,
  password: string,
  is_admin: boolean
}

export type AdminUsersApiResponse = {
  data: AdminUser[],
  hasMore: boolean,
  pageIndex: number
}
