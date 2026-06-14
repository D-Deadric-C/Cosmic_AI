import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/dio_client.dart';
import '../../../core/network/sse_client.dart';

class ChatMessage {
  ChatMessage({required this.role, required this.content, this.model});
  final String role; // user | assistant
  String content;
  String? model;
}

class ChatApi {
  ChatApi(this._dio, this._workspaceId);
  final Dio _dio;
  final String? _workspaceId;
  final _sse = SseClient();

  Future<String> createChat({String title = 'New chat'}) async {
    final res = await _dio.post('/chats', data: {'title': title});
    return res.data['data']['id'] as String;
  }

  Future<List<dynamic>> listChats() async {
    final res = await _dio.get('/chats');
    return (res.data['data'] as List?) ?? const [];
  }

  /// Streams assistant deltas + a terminal usage/meta payload.
  Stream<SseEvent> sendMessage({
    required String chatId,
    required String content,
    String mode = 'auto',
    String? provider,
    String? model,
  }) {
    return _sse.stream(
      path: '/chats/$chatId/messages',
      workspaceId: _workspaceId,
      body: {
        'content': content,
        'routing': {
          'mode': mode,
          if (provider != null) 'provider': provider,
          if (model != null) 'model': model,
        },
      },
    );
  }
}

final chatApiProvider = Provider<ChatApi>((ref) {
  final dio = ref.watch(dioProvider);
  final ws = ref.watch(activeWorkspaceProvider);
  return ChatApi(dio, ws);
});
