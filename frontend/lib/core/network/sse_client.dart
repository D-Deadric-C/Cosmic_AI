import 'dart:async';
import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:supabase_flutter/supabase_flutter.dart';

import '../config/env.dart';

/// One parsed Server-Sent Event.
class SseEvent {
  SseEvent(this.event, this.data);
  final String event;
  final Map<String, dynamic> data;
}

/// Streams Server-Sent Events from a POST endpoint (chat token streaming).
///
/// Note: add `http` to pubspec dependencies; Dio does not stream SSE cleanly
/// on web, so we use the platform http client here.
class SseClient {
  Stream<SseEvent> stream({
    required String path,
    required Map<String, dynamic> body,
    String? workspaceId,
  }) async* {
    final token = Env.supabaseConfigured
        ? Supabase.instance.client.auth.currentSession?.accessToken
        : null;
    final uri = Uri.parse('${Env.apiBaseUrl}/v1$path');

    final request = http.Request('POST', uri)
      ..headers['Content-Type'] = 'application/json'
      ..headers['Accept'] = 'text/event-stream'
      ..body = jsonEncode(body);
    if (token != null) request.headers['Authorization'] = 'Bearer $token';
    if (workspaceId != null) request.headers['X-Workspace-Id'] = workspaceId;

    final response = await http.Client().send(request);

    var currentEvent = 'message';
    await for (final chunk
        in response.stream.transform(utf8.decoder).transform(const LineSplitter())) {
      if (chunk.isEmpty) {
        currentEvent = 'message';
        continue;
      }
      if (chunk.startsWith('event:')) {
        currentEvent = chunk.substring(6).trim();
      } else if (chunk.startsWith('data:')) {
        final raw = chunk.substring(5).trim();
        if (raw == '[DONE]') return;
        try {
          yield SseEvent(currentEvent, jsonDecode(raw) as Map<String, dynamic>);
        } catch (_) {
          // ignore malformed keep-alive lines
        }
      }
    }
  }
}
