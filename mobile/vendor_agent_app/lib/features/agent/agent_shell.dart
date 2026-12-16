import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/app/role_mode/role_mode_controller.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';
import 'package:vendor_agent_app/features/agent/agent_profile_screen.dart';
import 'package:vendor_agent_app/features/agent/agent_tasks_screen.dart';
import 'package:vendor_agent_app/features/agent_operations/earnings_screen.dart';
import 'package:vendor_agent_app/features/shared/role_shell.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

class AgentShell extends ConsumerStatefulWidget {
  const AgentShell({super.key});

  @override
  ConsumerState<AgentShell> createState() => _AgentShellState();
}

class _AgentShellState extends ConsumerState<AgentShell> {
  int _index = 0;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final user = ref.watch(authControllerProvider).user;
    if (user == null) {
      return const Scaffold(body: AppLoadingView());
    }

    return RoleShell(
      key: const ValueKey(RoleMode.agent),
      mode: RoleMode.agent,
      availableModes: user.availableModes,
      selectedIndex: _index,
      onSelected: (index) => setState(() => _index = index),
      tabs: <RoleTab>[
        RoleTab(
          Icons.assignment_outlined,
          l10n.tasksTab,
          const AgentTasksScreen(),
          selectedIcon: Icons.assignment,
        ),
        RoleTab(
          Icons.account_balance_wallet_outlined,
          l10n.earningsTab,
          const AgentEarningsScreen(),
          selectedIcon: Icons.account_balance_wallet,
        ),
        RoleTab(
          Icons.person_outline,
          l10n.profileTab,
          const AgentProfileScreen(),
          selectedIcon: Icons.person,
        ),
      ],
    );
  }
}
