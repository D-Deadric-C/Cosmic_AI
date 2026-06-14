import 'package:flutter/material.dart';

import '../../../core/theme/cosmic_theme.dart';
import '../../../shared/widgets/glass_card.dart';

/// Knowledge Base: collections, upload, semantic search (scaffold).
class KnowledgeScreen extends StatelessWidget {
  const KnowledgeScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Knowledge Base')),
      body: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const TextField(
              decoration: InputDecoration(
                prefixIcon: Icon(Icons.search),
                hintText: 'Semantic search across your documents…',
              ),
            ),
            const SizedBox(height: 16),
            GlassCard(
              child: Column(
                children: [
                  const Icon(Icons.cloud_upload_outlined, size: 40, color: CosmicColors.accentCyan),
                  const SizedBox(height: 12),
                  const Text('Drop PDF, DOCX, TXT or Markdown to index'),
                  const SizedBox(height: 12),
                  FilledButton(onPressed: () {}, child: const Text('Upload documents')),
                ],
              ),
            ),
            const SizedBox(height: 24),
            const Text('Collections', style: TextStyle(fontWeight: FontWeight.w600)),
            const SizedBox(height: 12),
            Expanded(
              child: GridView.count(
                crossAxisCount:
                    MediaQuery.sizeOf(context).width >= 1024 ? 3 : 2,
                mainAxisSpacing: 12,
                crossAxisSpacing: 12,
                children: [
                  for (final name in ['Engineering Docs', 'Legal', 'Research'])
                    GlassCard(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          const Icon(Icons.folder_outlined, color: CosmicColors.brand),
                          const Spacer(),
                          Text(name, style: const TextStyle(fontWeight: FontWeight.w600)),
                          const Text('0 documents',
                              style: TextStyle(color: CosmicColors.textMuted, fontSize: 12)),
                        ],
                      ),
                    ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}
