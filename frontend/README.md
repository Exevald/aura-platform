# Aura frontend

React, TypeScript and Vite client organized with Model–View–Presenter:

- `src/model` contains API contracts and transport code and does not depend on React;
- `src/views` contains passive UI components that render props and emit user events;
- `src/presenters` coordinates requests, state, navigation, autosave and error handling;
- `src/App.tsx` declares routes and connects them to presenters.

Run `npm run lint`, `npm run test` and `npm run build` before delivery.

## Session behaviour

The browser keeps only the server-issued HttpOnly cookie; session identifiers are
never exposed to JavaScript. Authentication changes are propagated immediately
between tabs of the same origin with `BroadcastChannel`. When a tab becomes
visible or receives focus, it calls `/api/bff/v1/me` again, which also picks up
login and logout performed in another product on a sibling subdomain.

The local addresses use `aura-platform.test` and `<code>.aura-platform.test`, where
`code` comes from appreg. Login on the root domain issues one HttpOnly cookie for
`aura-platform.test`. Production uses `aura-platform.com`, HTTPS and
`AUTH_COOKIE_SECURE=true`. Appreg supplies module names, paths and hosts used by
navigation; changing the catalogue requires a coordinated service restart.
