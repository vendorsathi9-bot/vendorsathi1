import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/app/theme/app_theme.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/features/agent_operations/active_deliveries_screen.dart';
import 'package:vendor_agent_app/features/agent_operations/availability_screen.dart';
import 'package:vendor_agent_app/features/agent_operations/delivery_requests_screen.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

/// Agent task workspace: available requests and the agent's active deliveries
/// are kept apart by a segmented filter, matching the blueprint's Tasks list.
class AgentTasksScreen extends ConsumerStatefulWidget {
  const AgentTasksScreen({super.key});

  @override
  ConsumerState<AgentTasksScreen> createState() => _AgentTasksScreenState();
}

class _AgentTasksScreenState extends ConsumerState<AgentTasksScreen> {
  int _segment = 0;
  bool _activeVisited = false;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    return Column(
      children: <Widget>[
        Padding(
          padding: const EdgeInsets.fromLTRB(
            AppSpacing.x4,
            AppSpacing.x3,
            AppSpacing.x4,
            AppSpacing.x1,
          ),
          child: Row(
            children: <Widget>[
              Expanded(
                child: Text(
                  l10n.agentTasksTitle,
                  style: Theme.of(context).textTheme.titleMedium,
                ),
              ),
              TextButton.icon(
                onPressed: () {
                  announceLabel(ref, l10n.availabilityCapacity);
                  Navigator.of(context).push(
                    MaterialPageRoute<void>(
                      builder: (_) => const AgentAvailabilityScreen(),
                    ),
                  );
                },
                icon: const Icon(Icons.toggle_on_outlined),
                label: Text(l10n.availabilityCapacity),
              ),
            ],
          ),
        ),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x4),
          child: SegmentedButton<int>(
            segments: <ButtonSegment<int>>[
              ButtonSegment<int>(
                value: 0,
                label: Text(l10n.availableTasks),
                icon: const Icon(Icons.inbox_outlined),
              ),
              ButtonSegment<int>(
                value: 1,
                label: Text(l10n.activeTasks),
                icon: const Icon(Icons.local_shipping_outlined),
              ),
            ],
            selected: <int>{_segment},
            onSelectionChanged: (selection) {
              final next = selection.first;
              setState(() {
                _segment = next;
                if (next == 1) _activeVisited = true;
              });
              announceLabel(
                ref,
                next == 0 ? l10n.availableTasks : l10n.activeTasks,
              );
            },
          ),
        ),
        const SizedBox(height: AppSpacing.x2),
        Expanded(
          child: _segment == 0
              ? const DeliveryRequestsScreen()
              : _activeVisited
              ? const ActiveDeliveriesScreen()
              : const SizedBox.shrink(),
        ),
      ],
    );
  }
}
