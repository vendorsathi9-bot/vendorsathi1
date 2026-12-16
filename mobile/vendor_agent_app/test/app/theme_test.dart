import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:vendor_agent_app/app/theme/app_theme.dart';

void main() {
  test(
    'vendor/agent theme uses the centralized provisional green identity',
    () {
      expect(VendorColors.primary, const Color(0xFF1E7A4C));
      expect(VendorColors.primaryDeep, const Color(0xFF146C43));
      expect(VendorColors.primaryActionDeep, const Color(0xFF0F5C36));
      expect(VendorColors.soft, VendorColors.primarySoft);
      expect(VendorColors.cream, const Color(0xFFF6FBF7));

      final theme = buildVendorAgentTheme();
      expect(theme.colorScheme.primary, VendorColors.primaryActionDeep);
      expect(theme.colorScheme.primaryContainer, VendorColors.primarySoft);
      expect(theme.navigationBarTheme.indicatorColor, VendorColors.primarySoft);
    },
  );
}
