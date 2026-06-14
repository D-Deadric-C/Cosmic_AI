import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../data/chat_api.dart';

class ChatState {
  ChatState({
    this.chatId,
    this.messages = const [],
    this.streaming = false,
    this.routeModel,
  });

  final String? chatId;
  final List<ChatMessage> messages;
  final bool streaming;
  final String? routeModel;

  ChatState copyWith({
    String? chatId,
    List<ChatMessage>? messages,
    bool? streaming,
    String? routeModel,
  }) {
    return ChatState(
      chatId: chatId ?? this.chatId,
      messages: messages ?? this.messages,
      streaming: streaming ?? this.streaming,
      routeModel: routeModel ?? this.routeModel,
    );
  }
}

class ChatController extends Notifier<ChatState> {
  @override
  ChatState build() => ChatState();

  ChatApi get _api => ref.read(chatApiProvider);

  Future<void> send(String text) async {
    if (text.trim().isEmpty || state.streaming) return;

    var chatId = state.chatId;
    chatId ??= await _api.createChat();

    final userMsg = ChatMessage(role: 'user', content: text);
    final assistantMsg = ChatMessage(role: 'assistant', content: '');
    state = state.copyWith(
      chatId: chatId,
      messages: [...state.messages, userMsg, assistantMsg],
      streaming: true,
    );

    try {
      await for (final ev in _api.sendMessage(chatId: chatId, content: text)) {
        switch (ev.event) {
          case 'meta':
            state = state.copyWith(routeModel: ev.data['model'] as String?);
            assistantMsg.model = ev.data['model'] as String?;
          case 'delta':
            assistantMsg.content += (ev.data['text'] as String?) ?? '';
            state = state.copyWith(messages: [...state.messages]);
          case 'error':
            assistantMsg.content += '\n\n_Error: ${ev.data['message']}_';
            state = state.copyWith(messages: [...state.messages]);
        }
      }
    } finally {
      state = state.copyWith(streaming: false);
    }
  }

  void reset() => state = ChatState();
}

final chatControllerProvider =
    NotifierProvider<ChatController, ChatState>(ChatController.new);
