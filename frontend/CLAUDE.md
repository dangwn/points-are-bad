# CLAUDE.md - Points Are Bad Frontend

## Project Overview

Frontend for "Points Are Bad" (PAB), a sports match prediction app where users predict match scores, earn points, and compete on a leaderboard. Built as a Next.js Pages Router application with TypeScript.

## Tech Stack

- **Framework**: Next.js 13.2.4 (Pages Router)
- **Language**: TypeScript (strict mode)
- **UI**: React 18.2 with CSS Modules
- **Data Fetching**: React Query v3 (`react-query`)
- **Auth**: JWT access tokens (localStorage) + refresh tokens (HTTP-only cookie `X-Refresh-Token`), decoded client-side via `jwt-decode`
- **Linting**: ESLint with `next/core-web-vitals` config

## Directory Structure

```
src/
  pages/          # Next.js page routes (index, login, signup, predictions, leaderboard, settings, admin, 404)
  modules/        # Feature modules, each containing React components
    admin/        # Admin panel (match CRUD, points calculation)
    auth/         # HOC wrappers: withAuth, withUser, withLogin
    cookie/       # Cookie consent popup
    index/        # Home page (points table, upcoming matches)
    leaderboard/  # Leaderboard display
    login/        # Login form
    predictions/  # Predictions and results tables
    settings/     # User settings (edit profile, danger zone/delete)
    shared/       # Reusable components (Header, Loading, Error)
    signup/       # Sign-up form
  lib/            # Utilities and API clients
    accessToken.ts    # localStorage get/set/delete for JWT access token
    adminRequests.ts  # Admin API calls (match CRUD, points calculation)
    change.ts         # UI helpers (position suffix, date formatting, input validation)
    constants.ts      # Environment-driven config (API_HOST, CLIENT_HOST, etc.)
    queryClient.ts    # React Query client singleton
    requests.ts       # Main API calls (auth, matches, predictions, leaderboard, user)
  styles/         # CSS Modules (*.module.css) and global.css
  types/          # TypeScript type definitions (auth, match, predictions, points, leaderboard, user, token)
```

## Build and Run

```bash
npm run dev      # Start development server
npm run build    # Production build
npm run start    # Start production server
npm run lint     # Run ESLint
```

## Testing

No test framework or test files are present in the repository.

## Environment Variables

Defined in `src/lib/constants.ts` with defaults:

| Variable | Default | Description |
|---|---|---|
| `CLIENT_HOST` | `https://points-are-bad.com` | Frontend base URL |
| `API_HOST` | `https://api.points-are-bad.com` | Backend API base URL |
| `NULL_PREDICTION_PENALTY` | `10` | Points penalty for missing predictions |

## Key Conventions and Patterns

- **Page composition**: Page files in `src/pages/` are thin -- they import a module component and wrap it with an auth HOC (e.g., `export default withAuth(HomePage)`).
- **Auth HOCs**: Three higher-order components control access:
  - `withAuth` -- refreshes the access token on mount, redirects to `/login` if no valid session
  - `withUser` -- injects `username` and `isAdmin` props by decoding the JWT
  - `withLogin` -- redirects already-authenticated users away from login/signup pages
- **API layer**: All backend calls live in `src/lib/requests.ts` (user-facing) and `src/lib/adminRequests.ts` (admin). They use raw `fetch()` with the `Authorization` header set to the access token from localStorage.
- **Token management**: Access tokens are stored in `localStorage` under key `access_token`. Refresh tokens are handled as HTTP-only cookies (`X-Refresh-Token`) managed by the backend; the frontend uses `credentials: 'include'` on auth requests.
- **React Query**: Used for server state with `refetchOnWindowFocus: false` as a common option. The query client is a simple singleton.
- **Path aliases**: `@/*` maps to `./src/*` (configured in `tsconfig.json`).
- **CSS Modules**: Per-component styling via `*.module.css` files in `src/styles/`, organized to mirror the module structure.
- **Types**: All API response and request shapes are defined in `src/types/`. Type names use PascalCase. API field names use snake_case (matching the backend).
- **Admin gating**: Admin pages check `is_admin` from the session user query and render an error component if the user is not an admin.
