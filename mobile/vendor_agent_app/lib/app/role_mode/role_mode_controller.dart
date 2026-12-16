import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/auth/auth_repository.dart';

enum RoleMode { vendor, agent }

extension AuthUserRoleModes on AuthUser {
  /// Only roles returned by the authenticated `/auth/me` response can enable
  /// a mode. Local flags or client-supplied role/vendor IDs are ignored.
  List<RoleMode> get availableModes {
    final modes = <RoleMode>[];
    if (roles.contains('vendor')) modes.add(RoleMode.vendor);
    if (roles.contains('delivery_agent')) modes.add(RoleMode.agent);
    return modes;
  }

  bool supports(RoleMode mode) => availableModes.contains(mode);

  RoleMode? get defaultMode {
    final modes = availableModes;
    return modes.isEmpty ? null : modes.first;
  }
}

class RoleModeController extends Notifier<RoleMode?> {
  @override
  RoleMode? build() => null;

  void choose(RoleMode mode) => state = mode;

  void reset() => state = null;

  void syncWith(AuthUser user) {
    final available = user.availableModes;
    if (state == null || !available.contains(state)) {
      state = user.defaultMode;
    }
  }
}

final roleModeControllerProvider =
    NotifierProvider<RoleModeController, RoleMode?>(RoleModeController.new);
