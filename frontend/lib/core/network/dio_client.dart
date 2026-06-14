import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:supabase_flutter/supabase_flutter.dart';

import '../config/env.dart';

/// Holds the active workspace id (sent as X-Workspace-Id on every request).
final activeWorkspaceProvider = StateProvider<String?>((ref) => null);

/// Configured Dio client with auth + workspace interceptors.
final dioProvider = Provider<Dio>((ref) {
  final dio = Dio(
    BaseOptions(
      baseUrl: '${Env.apiBaseUrl}/v1',
      connectTimeout: const Duration(seconds: 15),
      receiveTimeout: const Duration(seconds: 120),
    ),
  );

  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (options, handler) {
        final token = Env.supabaseConfigured
            ? Supabase.instance.client.auth.currentSession?.accessToken
            : null;
        if (token != null) {
          options.headers['Authorization'] = 'Bearer $token';
        }
        final ws = ref.read(activeWorkspaceProvider);
        if (ws != null) {
          options.headers['X-Workspace-Id'] = ws;
        }
        handler.next(options);
      },
      onError: (e, handler) async {
        // Attempt a token refresh on 401, then retry once.
        if (e.response?.statusCode == 401 && Env.supabaseConfigured) {
          try {
            await Supabase.instance.client.auth.refreshSession();
            final token = Supabase.instance.client.auth.currentSession?.accessToken;
            if (token != null) {
              final req = e.requestOptions;
              req.headers['Authorization'] = 'Bearer $token';
              final clone = await dio.fetch(req);
              return handler.resolve(clone);
            }
          } catch (_) {
            // fall through to original error
          }
        }
        handler.next(e);
      },
    ),
  );

  return dio;
});
