import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

/// The Cosmic Design Language — dark-mode-first, glassmorphism, modern SaaS.
/// Token values mirror docs/11-design-system.md.
class CosmicColors {
  static const bgBase = Color(0xFF0A0B0F);
  static const bgElevated = Color(0xFF12141B);
  static const glassFill = Color(0x0AFFFFFF); // ~4% white
  static const glassStroke = Color(0x14FFFFFF); // ~8% white
  static const textPrimary = Color(0xFFECEDEF);
  static const textMuted = Color(0xFF9AA0AA);
  static const brand = Color(0xFF6D5EF8);
  static const accentCyan = Color(0xFF22D3EE);
  static const success = Color(0xFF34D399);
  static const warning = Color(0xFFFBBF24);
  static const danger = Color(0xFFF87171);

  static const brandGradient = LinearGradient(
    colors: [brand, accentCyan],
    begin: Alignment.topLeft,
    end: Alignment.bottomRight,
  );
}

class CosmicTheme {
  static ThemeData dark() {
    final base = ThemeData.dark(useMaterial3: true);
    final scheme = ColorScheme.fromSeed(
      seedColor: CosmicColors.brand,
      brightness: Brightness.dark,
    ).copyWith(
      surface: CosmicColors.bgBase,
      primary: CosmicColors.brand,
      secondary: CosmicColors.accentCyan,
      error: CosmicColors.danger,
    );

    return base.copyWith(
      colorScheme: scheme,
      scaffoldBackgroundColor: CosmicColors.bgBase,
      textTheme: GoogleFonts.interTextTheme(base.textTheme).apply(
        bodyColor: CosmicColors.textPrimary,
        displayColor: CosmicColors.textPrimary,
      ),
      appBarTheme: const AppBarTheme(
        backgroundColor: Colors.transparent,
        elevation: 0,
        scrolledUnderElevation: 0,
      ),
      cardTheme: CardThemeData(
        color: CosmicColors.bgElevated,
        elevation: 0,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: CosmicColors.glassFill,
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(8),
          borderSide: const BorderSide(color: CosmicColors.glassStroke),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(8),
          borderSide: const BorderSide(color: CosmicColors.glassStroke),
        ),
      ),
    );
  }
}
