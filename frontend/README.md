# Cosmic Frontend (Flutter — Web + Mobile)

Single Flutter codebase targeting **Web, Android and iOS**. Riverpod · GoRouter ·
Dio · Material 3 · dark-mode-first glassmorphism.

## Run

```bash
flutter pub get

# Web
flutter run -d chrome \
  --dart-define=API_BASE_URL=http://localhost:8080 \
  --dart-define=SUPABASE_URL=https://YOUR.supabase.co \
  --dart-define=SUPABASE_ANON_KEY=YOUR_ANON_KEY

# Mobile
flutter run            # with a device/emulator attached
```

Generate Freezed/Riverpod code when you add annotated models:

```bash
dart run build_runner build --delete-conflicting-outputs
```

## Structure

See [`docs/04-flutter-structure.md`](../docs/04-flutter-structure.md). Feature-first
clean architecture under `lib/features/*` with shared theme, router, network and
widgets under `lib/core` and `lib/shared`.

## Implemented in this scaffold

- Theme (Cosmic Design Language), responsive `AppShell`, GoRouter + auth guard.
- Supabase auth (email/Google/GitHub/reset) on the login screen.
- Dio client (JWT + workspace headers, 401 refresh) and SSE client.
- Streaming chat workspace (markdown rendering, route badge).
- Providers (BYO keys) screen wired to the backend (add/test/enable).
- Knowledge base, agents, dashboard scaffolds.
