# AGENTS.md - Points Are Bad Frontend

## Project Overview

Frontend for "Points Are Bad", a football score-prediction web app where users predict match scores, earn points, and compete on a leaderboard. Built with Next.js 13 Pages Router and strict TypeScript.

## Tech Stack

- **Framework**: Next.js 13 (Pages Router)
- **Language**: TypeScript (strict mode)
- **UI**: React 18 with CSS Modules
- **Data Fetching**: React Query v3
- **Auth**: JWT access token in localStorage + refresh token cookie (`X-Refresh-Token`)
- **Linting**: ESLint with `next/core-web-vitals`

## Commands

```bash
npm run dev      # Start dev server (localhost:3000)
npm run build    # Production build (also serves as type-check)
npm run start    # Start production server
npm run lint     # ESLint
```

There is no test suite configured.

## Directory Structure

```
src/
  pages/          # Next.js page routes (thin wrappers)
  modules/        # Feature modules (admin, auth, leaderboard, login, predictions, settings, signup, shared)
  lib/            # Utilities and API clients
    accessToken.ts    # localStorage get/set/delete for JWT
    adminRequests.ts  # Admin API calls (match CRUD, points calculation, user management)
    requests.ts       # User API calls (auth, matches, predictions, leaderboard)
    queryClient.ts    # React Query singleton
    constants.ts      # Environment-driven config
    change.ts         # UI helpers (position suffix, date formatting)
  styles/         # CSS Modules and global.css
  types/          # TypeScript type definitions
```

## Environment Variables

Defined in `src/lib/constants.ts` (all `NEXT_PUBLIC_`):

| Variable | Default | Description |
|---|---|---|
| `NEXT_PUBLIC_API_HOST` | `https://api.pointsarebad.com` | Backend API base URL |
| `NEXT_PUBLIC_CLIENT_HOST` | `https://pointsarebad.com` | Frontend base URL |
| `NEXT_PUBLIC_NULL_PREDICTION_PENALTY` | `10` | Points penalty for missing predictions |
| `NEXT_PUBLIC_PREDICTION_CUTOFF_TIMESTAMP_UTC` | `12:00 AM UTC` | Prediction submission deadline |

For local development, set `NEXT_PUBLIC_API_HOST` to your local backend.

## Key Conventions

- **Page composition**: Files in `src/pages/` should remain thin wrappers that import a module and apply an auth HOC.
- **Auth HOCs**: `withAuth` refreshes token and redirects invalid sessions to `/login`; `withUser` injects session props; `withLogin` redirects authenticated users away from login/signup.
- **API layer**: `src/lib/requests.ts` (user-facing) and `src/lib/adminRequests.ts` (admin) use raw `fetch()` with `Authorization` from `getAccessToken()`.
- **Token handling**: Access token in localStorage, refresh token in HTTP-only cookie; authenticated requests include `credentials: 'include'`.
- **React Query**: v3 with `refetchOnWindowFocus: false` as the default behavior.
- **Path alias**: `@/*` maps to `./src/*`.
- **Types**: Use PascalCase type names with snake_case fields matching backend payloads.
- **Admin gating**: Admin pages check `is_admin` from the session user and render an error view for non-admin users.
- **Admin users UI**: `src/modules/admin/UserAdmin.tsx` supports regex search, pagination in groups of 5, and admin password updates via modal.
- **Header admin nav**: Use in-app navigation (`router.push('/admin')`), not new tabs.
