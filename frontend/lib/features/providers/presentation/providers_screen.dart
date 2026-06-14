import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/dio_client.dart';
import '../../../core/theme/cosmic_theme.dart';
import '../../../shared/widgets/glass_card.dart';

/// Loads the workspace's configured providers (BYO keys, masked).
final providersListProvider = FutureProvider.autoDispose<List<dynamic>>((ref) async {
  final dio = ref.watch(dioProvider);
  final res = await dio.get('/providers');
  return (res.data['data'] as List?) ?? const [];
});

const _kinds = [
  'openai', 'anthropic', 'gemini', 'grok', 'deepseek', 'openrouter', 'ollama',
];

class ProvidersScreen extends ConsumerWidget {
  const ProvidersScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final providers = ref.watch(providersListProvider);
    return Scaffold(
      appBar: AppBar(title: const Text('AI Providers')),
      floatingActionButton: FloatingActionButton.extended(
        onPressed: () => _showAddSheet(context, ref),
        icon: const Icon(Icons.add),
        label: const Text('Add provider'),
      ),
      body: providers.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => Center(child: Text('Failed to load: $e')),
        data: (list) => list.isEmpty
            ? const Center(child: Text('No providers yet. Add your API keys to begin.'))
            : ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  for (final p in list) _ProviderTile(p: p as Map<String, dynamic>),
                ],
              ),
      ),
    );
  }

  void _showAddSheet(BuildContext context, WidgetRef ref) {
    var kind = _kinds.first;
    final keyCtl = TextEditingController();
    final labelCtl = TextEditingController();
    showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      builder: (ctx) => Padding(
        padding: EdgeInsets.fromLTRB(
          16, 16, 16, MediaQuery.viewInsetsOf(ctx).bottom + 16,
        ),
        child: StatefulBuilder(
          builder: (ctx, setState) => Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const Text('Add provider', style: TextStyle(fontSize: 18, fontWeight: FontWeight.w600)),
              const SizedBox(height: 16),
              DropdownButtonFormField<String>(
                initialValue: kind,
                decoration: const InputDecoration(labelText: 'Provider'),
                items: [for (final k in _kinds) DropdownMenuItem(value: k, child: Text(k))],
                onChanged: (v) => setState(() => kind = v ?? kind),
              ),
              const SizedBox(height: 12),
              TextField(controller: labelCtl, decoration: const InputDecoration(labelText: 'Label (optional)')),
              const SizedBox(height: 12),
              if (kind != 'ollama')
                TextField(
                  controller: keyCtl,
                  decoration: const InputDecoration(labelText: 'API key'),
                  obscureText: true,
                ),
              const SizedBox(height: 20),
              FilledButton(
                onPressed: () async {
                  await ref.read(dioProvider).post('/providers', data: {
                    'kind': kind,
                    'label': labelCtl.text,
                    'api_key': keyCtl.text,
                  });
                  ref.invalidate(providersListProvider);
                  if (ctx.mounted) Navigator.pop(ctx);
                },
                child: const Text('Save'),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _ProviderTile extends ConsumerWidget {
  const _ProviderTile({required this.p});
  final Map<String, dynamic> p;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final status = p['status'] as String? ?? 'unknown';
    final color = switch (status) {
      'healthy' => CosmicColors.success,
      'error' => CosmicColors.danger,
      _ => CosmicColors.textMuted,
    };
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: GlassCard(
        child: Row(
          children: [
            CircleAvatar(radius: 6, backgroundColor: color),
            const SizedBox(width: 12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(p['label'] as String? ?? p['kind'] as String,
                      style: const TextStyle(fontWeight: FontWeight.w600)),
                  Text('${p['kind']} · ${p['api_key_masked'] ?? 'no key'}',
                      style: const TextStyle(color: CosmicColors.textMuted, fontSize: 12)),
                ],
              ),
            ),
            TextButton(
              onPressed: () async {
                await ref.read(dioProvider).post('/providers/${p['id']}/test');
                ref.invalidate(providersListProvider);
              },
              child: const Text('Test'),
            ),
            Switch(
              value: p['enabled'] as bool? ?? false,
              onChanged: (v) async {
                await ref.read(dioProvider).patch('/providers/${p['id']}', data: {'enabled': v});
                ref.invalidate(providersListProvider);
              },
            ),
          ],
        ),
      ),
    );
  }
}
