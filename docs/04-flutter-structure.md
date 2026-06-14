# 04 — Flutter Folder Structure (Feature-First Clean Architecture)

Stack: **Flutter · Riverpod · GoRouter · Freezed · Dio · Material 3**.
Dark-mode-first, glassmorphism, responsive (single codebase → web + Android + iOS).

```
frontend/
├── lib/
│   ├── main.dart                     # bootstrap + ProviderScope
│   ├── app.dart                      # MaterialApp.router + theme
│   ├── core/
│   │   ├── config/                   # env, constants, endpoints
│   │   ├── theme/                    # CosmicTheme, colors, glass, typography
│   │   ├── router/                   # GoRouter + auth redirect guards
│   │   ├── network/                  # Dio client, interceptors, SSE client
│   │   ├── error/                    # failure types, error mapper
│   │   └── utils/                    # responsive helpers, formatters
│   ├── shared/
│   │   ├── widgets/                  # GlassCard, GradientButton, etc.
│   │   ├── providers/                # global Riverpod providers (auth, theme)
│   │   └── models/                   # shared Freezed models
│   └── features/
│       ├── auth/                     # login, oauth, reset password
│       │   ├── data/                 # datasource + repository impl
│       │   ├── domain/               # entities + repository iface
│       │   └── presentation/         # screens + widgets + controllers
│       ├── chat/                     # streaming workspace
│       ├── code_studio/              # Monaco-backed editor (web), agent edits
│       ├── documents/                # PDF/DOCX workspace
│       ├── knowledge_base/           # collections, upload, semantic search
│       ├── agents/                   # agent launcher + run timeline
│       ├── providers/                # BYO keys management
│       ├── dashboard/                # usage analytics
│       └── settings/                 # profile, theme, providers, billing
├── assets/                           # fonts, icons, lottie
├── web/                              # index.html (Monaco loader), manifest
├── pubspec.yaml
└── analysis_options.yaml
```

## Layering inside a feature

```
presentation (Widgets + Riverpod controllers)
      │  watches
      ▼
domain (entities + repository interface + usecases)
      │  implemented by
      ▼
data (Dio datasource + DTOs ↔ entity mappers + repository impl)
```

## State management

- **Riverpod** (`AsyncNotifier` / `Notifier`) for all app state; no global
  singletons.
- **GoRouter** with a `redirect` that reads the auth provider → unauthenticated
  users bounce to `/login`.
- **Freezed** for immutable models + unions (e.g. `ChatEvent.delta | .usage | .done`).
- **Dio** with interceptors: attach Supabase JWT, refresh on 401, log, retry.

## Streaming

`core/network/sse_client.dart` consumes `text/event-stream` from the Go gateway
and yields `ChatEvent`s into the chat controller for token-by-token rendering.

## Responsive strategy

`core/utils/responsive.dart` exposes `Breakpoints` (mobile < 600, tablet < 1024,
desktop ≥ 1024). A persistent `NavigationRail` on wide screens collapses to a
`BottomNavigationBar`/drawer on mobile. The same widgets reflow — no separate
codebases.
