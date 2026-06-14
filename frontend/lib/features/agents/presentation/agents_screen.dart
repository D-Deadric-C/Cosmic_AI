import 'package:flutter/material.dart';

import '../../../core/theme/cosmic_theme.dart';
import '../../../shared/widgets/glass_card.dart';

class _Agent {
  const _Agent(this.name, this.description, this.icon);
  final String name;
  final String description;
  final IconData icon;
}

const _agents = [
  _Agent('Coding Agent', 'Generate, refactor, debug and edit code.', Icons.terminal),
  _Agent('Research Agent', 'Multi-source research with citations.', Icons.travel_explore),
  _Agent('Document Agent', 'Summarize, rewrite and cite documents.', Icons.description_outlined),
  _Agent('Data Analysis Agent', 'Analyze datasets and surface insights.', Icons.query_stats),
  _Agent('Presentation Agent', 'Turn content into slides + notes.', Icons.slideshow),
];

class AgentsScreen extends StatelessWidget {
  const AgentsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('AI Agents')),
      body: GridView.count(
        padding: const EdgeInsets.all(16),
        crossAxisCount: MediaQuery.sizeOf(context).width >= 1024 ? 3 : 1,
        mainAxisSpacing: 12,
        crossAxisSpacing: 12,
        childAspectRatio: 2.4,
        children: [
          for (final a in _agents)
            GlassCard(
              child: Row(
                children: [
                  CircleAvatar(
                    backgroundColor: CosmicColors.brand.withValues(alpha: 0.2),
                    child: Icon(a.icon, color: CosmicColors.brand),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: [
                        Text(a.name, style: const TextStyle(fontWeight: FontWeight.w600)),
                        const SizedBox(height: 4),
                        Text(a.description,
                            style: const TextStyle(color: CosmicColors.textMuted, fontSize: 12)),
                      ],
                    ),
                  ),
                ],
              ),
            ),
        ],
      ),
    );
  }
}
