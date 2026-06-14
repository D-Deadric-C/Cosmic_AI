import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:supabase_flutter/supabase_flutter.dart';

import '../../features/agents/presentation/agents_screen.dart';
import '../../features/auth/presentation/login_screen.dart';
import '../../features/chat/presentation/chat_screen.dart';
import '../../features/dashboard/presentation/dashboard_screen.dart';
import '../../features/knowledge_base/presentation/knowledge_screen.dart';
import '../../features/providers/presentation/providers_screen.dart';
import '../../shared/providers/auth_provider.dart';
import '../../shared/widgets/app_shell.dart';
import '../config/env.dart';

final routerProvider = Provider<GoRouter>((ref) {
  return GoRouter(
    initialLocation: '/chat',
    refreshListenable: _AuthListenable(ref),
    redirect: (context, state) {
      // Dev preview: no Supabase configured → browse the whole app freely.
      if (!Env.supabaseConfigured) {
        return state.matchedLocation == '/login' ? '/chat' : null;
      }
      final loggedIn = Supabase.instance.client.auth.currentSession != null;
      final loggingIn = state.matchedLocation == '/login';
      if (!loggedIn) return loggingIn ? null : '/login';
      if (loggingIn) return '/chat';
      return null;
    },
    routes: [
      GoRoute(path: '/login', builder: (_, __) => const LoginScreen()),
      ShellRoute(
        builder: (context, state, child) => AppShell(child: child),
        routes: [
          GoRoute(path: '/chat', builder: (_, __) => const ChatScreen()),
          GoRoute(path: '/knowledge', builder: (_, __) => const KnowledgeScreen()),
          GoRoute(path: '/agents', builder: (_, __) => const AgentsScreen()),
          GoRoute(path: '/dashboard', builder: (_, __) => const DashboardScreen()),
          GoRoute(path: '/providers', builder: (_, __) => const ProvidersScreen()),
        ],
      ),
    ],
  );
});

/// Bridges Riverpod auth state changes into GoRouter's refresh mechanism.
class _AuthListenable extends ChangeNotifier {
  _AuthListenable(Ref ref) {
    ref.listen(authStateProvider, (_, __) => notifyListeners());
  }
}
