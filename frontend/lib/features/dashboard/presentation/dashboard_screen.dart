import 'package:flutter/material.dart';

import '../../../core/theme/cosmic_theme.dart';
import '../../../shared/widgets/glass_card.dart';

class DashboardScreen extends StatelessWidget {
  const DashboardScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final stats = [
      ('Tokens (30d)', '1.2M', Icons.token_outlined),
      ('Cost (30d)', r'$42.18', Icons.attach_money),
      ('Requests', '8,431', Icons.swap_horiz),
      ('Active providers', '5', Icons.vpn_key_outlined),
    ];
    return Scaffold(
      appBar: AppBar(title: const Text('Dashboard')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          GridView.count(
            shrinkWrap: true,
            physics: const NeverScrollableScrollPhysics(),
            crossAxisCount: MediaQuery.sizeOf(context).width >= 1024 ? 4 : 2,
            mainAxisSpacing: 12,
            crossAxisSpacing: 12,
            childAspectRatio: 1.8,
            children: [
              for (final s in stats)
                GlassCard(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Icon(s.$3, color: CosmicColors.accentCyan),
                      const Spacer(),
                      Text(s.$2,
                          style: const TextStyle(fontSize: 24, fontWeight: FontWeight.bold)),
                      Text(s.$1,
                          style: const TextStyle(color: CosmicColors.textMuted, fontSize: 12)),
                    ],
                  ),
                ),
            ],
          ),
          const SizedBox(height: 24),
          const Text('Recent activity', style: TextStyle(fontWeight: FontWeight.w600)),
          const SizedBox(height: 12),
          GlassCard(
            child: Column(
              children: [
                for (final t in ['Chat with Claude', 'Indexed report.pdf', 'Ran Research Agent'])
                  ListTile(
                    leading: const Icon(Icons.history),
                    title: Text(t),
                    contentPadding: EdgeInsets.zero,
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
