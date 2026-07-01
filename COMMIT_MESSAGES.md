# Commit Messages

## Commit 1: Fix Next.js Turbopack panic with route groups
```
fix: resolve Turbopack panic with (auth) route groups

- Remove explicit turbopack.root from next.config.js
- Delete empty root package-lock.json that caused incorrect project root detection
- This fixes the "Resource path needs to be on project filesystem" error
```

## Commit 2: Fix login redirect race condition and SameSite cookie blocking
```
fix: resolve login redirect stuck on login page

- Add loginSuccess state + useEffect in LoginForm to wait for isAuthenticated
- Change apiClient baseURL from http://localhost:8080/api to /api (relative)
- This ensures SameSite=Lax cookies are sent with same-origin proxy requests
- Prevents race condition where router.push fires before setUser completes
```

## Commit 3: Fix WebSocket close 1005 error
```
fix: send proper WebSocket close code 1000 instead of 1005

- Change ws.close() to ws.close(1000, 'WebSocket Error') in webSocketContext
- Close code 1005 (No Status Rcvd) was being sent due to missing close code
```

## Commit 4: Restructure app layouts for proper page rendering
```
refactor: restructure root and dashboard layouts

- Root layout now only contains providers (Auth, WebSocket, Notification)
- Move Navbar and Sidebar to dashboard layout
- Dashboard layout wraps content with ProtectedRoute + layout components
- Restore landing page at / (remove authenticated user redirect to /feed)
```

## Commit 5: Add debug logging for authentication flow
```
chore: add debug console.log statements to login flow

- Add logging to LoginForm.js for loginSuccess, isAuthenticated, user state
- Add logging to AuthContext.js for refreshUser success/error
- Helps diagnose authentication and redirect issues during development
```

## Commit 6: Implement missing backend post repositories
```
feat: implement missing post repositories and wire up dependency injection

- Create post_repository.go with full SQLite CRUD operations
- Create comment_repository.go for comment operations
- Create reaction_repository.go for like/reaction operations
- Create user_repository.go for user lookups
- Create image_repository.go for image metadata
- Create group_repository.go for group operations
- Wire up all repositories in main.go NewPostService()
- Move PostFilter to models package to avoid import cycles
- Fix database schema mismatches (remove deleted_at, fix column names)
- This fixes the 500 error on /api/posts caused by nil repositories
```

## Commit 7: Fix frontend styling and remove stray code
```
fix: restore frontend styling and remove stray JSX

- Create postcss.config.js to enable Tailwind CSS processing
- Remove stray test JSX from bottom of LoginForm.js that caused blank page
- This fixes the blank page and missing Tailwind styles
```
