import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'core/router/app_router.dart';
import 'core/theme/cosmic_theme.dart';

class CosmicApp extends ConsumerWidget {
  const CosmicApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final router = ref.watch(routerProvider);
    return MaterialApp.router(
      title: 'Cosmic',
      debugShowCheckedModeBanner: false,
      theme: CosmicTheme.dark(),
      darkTheme: CosmicTheme.dark(),
      themeMode: ThemeMode.dark,
      routerConfig: router,
    );
  }
}
