# AGENTS.md - Points Are Bad Frontend

## Project Overview

Frontend for "Points Are Bad", a score-prediction web app where users predict football match scores, earn points, and compete on a leaderboard. Built as a Next.js Pages Router application with TypeScript.

## Tech Stack

- **Framework**: Next.js 13 (Pages Router)
- **Language**: TypeScript (strict mode)
- **UI**: React 18 with CSS Modules
- **Data Fetching**: React Query v3
- **Auth**: JWT access tokens (localStorage) + refresh tokens (HTTP-only cookie `X-Refresh-Token`)
- **Linting**: ESLint with `next/core-web-vitals`

## Directory Structure

```
src/
  pages/          # Next.js page routes
  modules/        # Feature modules (admin, auth, leaderboard, login, predictions, settings, signup, shared)
  lib/            # Utilities and API clients
    accessToken.ts    # localStorage get/set/delete for JWT
    adminRequests.ts  # Admin API calls (match CRUD, points calculation)
    requests.ts       # User API calls (auth, matches, predictions, leaderboard)
    queryClient.ts    # React Query singleton
    constants.ts      # Environment-driven config
    change.ts         # UI helpers (position suffix, date formatting)
  styles/         # CSS Modules and global.css
  types/          # TypeScript type definitions
```

## Build and Run

```bash
npm run dev      # Development server
npm run build    # Production build
npm run start    # Production server
npm run lint     # ESLint
```

## Environment Variables

Defined in `src/lib/constants.ts`:

| Variable | Default | Description |
|---|---|---|
| `NEXT_PUBLIC_CLIENT_HOST` | `https://points-are-bad.com` | Frontend base URL |
| `NEXT_PUBLIC_API_HOST` | `https://api.points-are-bad.com` | Backend API base URL |
| `NEXT_PUBLIC_NULL_PREDICTION_PENALTY` | `10` | Points penalty for missing predictions |

## Key Conventions

- **Page composition**: Page files in `src/pages/` are thin wrappers that import a module component and wrap with an auth HOC.
- **Auth HOCs**: `withAuth` (refresh + redirect), `withUser` (inject session props), `withLogin` (redirect authenticated users).
- **API layer**: `src/lib/requests.ts` (user-facing) and `src/lib/adminRequests.ts` (admin). Raw `fetch()` with `Authorization` header.
- **Token management**: Access tokens in localStorage. Refresh tokens as HTTP-only cookies managed by the backend (`credentials: 'include'`).
- **Path aliases**: `@/*` maps to `./src/*`.
- **Types**: API shapes in `src/types/`. PascalCase names, snake_case fields matching the backend.
- **Admin gating**: Admin pages check `is_admin` from the session user and render an error component if not admin.
- **Admin users UI**: `src/modules/admin/UserAdmin.tsx` supports regex search, paged loading in groups of 5, and admin password updates via modal popup.
- **Header admin nav**: The menu `Admin` action uses in-app navigation (`router.push('/admin')`) instead of opening a new tab.
