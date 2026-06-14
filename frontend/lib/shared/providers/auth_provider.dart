import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:supabase_flutter/supabase_flutter.dart';

import '../../core/config/env.dart';

/// Streams Supabase auth state so the router can react to sign in/out.
final authStateProvider = StreamProvider<AuthState>((ref) {
  if (!Env.supabaseConfigured) return const Stream.empty();
  return Supabase.instance.client.auth.onAuthStateChange;
});

/// Convenience: is there a current session?
final isAuthenticatedProvider = Provider<bool>((ref) {
  ref.watch(authStateProvider); // rebuild on changes
  if (!Env.supabaseConfigured) return false;
  return Supabase.instance.client.auth.currentSession != null;
});

/// Auth actions (email + OAuth + reset) backed by Supabase.
class AuthController {
  final _auth = Supabase.instance.client.auth;

  Future<void> signInWithEmail(String email, String password) =>
      _auth.signInWithPassword(email: email, password: password);

  Future<void> signUpWithEmail(String email, String password) =>
      _auth.signUp(email: email, password: password);

  Future<void> signInWithGoogle() =>
      _auth.signInWithOAuth(OAuthProvider.google);

  Future<void> signInWithGitHub() =>
      _auth.signInWithOAuth(OAuthProvider.github);

  Future<void> resetPassword(String email) =>
      _auth.resetPasswordForEmail(email);

  Future<void> signOut() => _auth.signOut();
}

final authControllerProvider = Provider<AuthController>((ref) => AuthController());
