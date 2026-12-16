import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';

class AgentAvailabilityScreen extends ConsumerStatefulWidget {
  const AgentAvailabilityScreen({super.key});
  @override
  ConsumerState<AgentAvailabilityScreen> createState() =>
      _AgentAvailabilityScreenState();
}

class _AgentAvailabilityScreenState
    extends ConsumerState<AgentAvailabilityScreen> {
  late Future<Map<String, dynamic>> agent;
  bool busy = false;
  String? error;
  @override
  void initState() {
    super.initState();
    agent = _load();
  }

  Future<Map<String, dynamic>> _load() async =>
      (await ref.read(apiClientProvider).get('/agent/availability')
              as Map<String, dynamic>)['agent']
          as Map<String, dynamic>;
  void _refresh() => setState(() => agent = _load());
  String _label(String en, String hi, String kn) =>
      switch (Localizations.localeOf(context).languageCode) {
        'hi' => hi,
        'kn' => kn,
        _ => en,
      };
  Future<void> _set(bool available) async {
    setState(() {
      busy = true;
      error = null;
    });
    try {
      await ref
          .read(apiClientProvider)
          .patch(
            '/agent/availability',
            body: {'status': available ? 'available' : 'unavailable'},
          );
      _refresh();
    } catch (e) {
      if (mounted) {
        setState(() => error = e.toString());
      }
    } finally {
      if (mounted) {
        setState(() => busy = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) => FutureBuilder<Map<String, dynamic>>(
    future: agent,
    builder: (context, snapshot) {
      if (snapshot.connectionState != ConnectionState.done) {
        return const AppLoadingView();
      }
      if (snapshot.hasError) {
        return AppErrorView(
          message: snapshot.error.toString(),
          onRetry: _refresh,
        );
      }
      final data = snapshot.data!;
      final approved = data['approval_status'] == 'approved';
      final available = data['availability_status'] == 'available';
      final cap = data['max_active_deliveries'];
      return RefreshIndicator(
        onRefresh: () async {
          _refresh();
          await agent;
        },
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Text(
              _label('Availability', 'उपलब्धता', 'ಲಭ್ಯತೆ'),
              style: Theme.of(context).textTheme.titleLarge,
            ),
            const SizedBox(height: 12),
            SwitchListTile(
              title: Text(
                available
                    ? _label('Available', 'उपलब्ध', 'ಲಭ್ಯ')
                    : _label('Unavailable', 'अनुपलब्ध', 'ಲಭ್ಯವಿಲ್ಲ'),
              ),
              subtitle: Text(
                _label(
                  'Receive delivery requests while available and below capacity.',
                  'उपलब्ध और सीमा से नीचे होने पर डिलीवरी अनुरोध प्राप्त करें।',
                  'ಲಭ್ಯವಿದ್ದಾಗ ಮತ್ತು ಮಿತಿಗಿಂತ ಕಡಿಮೆ ಇದ್ದಾಗ ವಿತರಣೆ ವಿನಂತಿಗಳನ್ನು ಸ್ವೀಕರಿಸಿ.',
                ),
              ),
              value: available,
              onChanged: approved && !busy
                  ? (value) {
                      announceLabel(
                        ref,
                        value
                            ? _label('Available', 'उपलब्ध', 'ಲಭ್ಯ')
                            : _label('Unavailable', 'अनुपलब्ध', 'ಲಭ್ಯವಿಲ್ಲ'),
                      );
                      _set(value);
                    }
                  : null,
            ),
            if (!approved)
              Text(
                _label(
                  'Admin approval is required.',
                  'प्रशासक की स्वीकृति आवश्यक है।',
                  'ನಿರ್ವಾಹಕರ ಅನುಮೋದನೆ ಅಗತ್ಯವಿದೆ.',
                ),
              ),
            if (cap == null)
              Text(
                _label(
                  'Agent capacity has not been configured.',
                  'एजेंट सीमा अभी तय नहीं हुई है।',
                  'ಏಜೆಂಟ್ ಮಿತಿ ಇನ್ನೂ ನಿಗದಿಯಾಗಿಲ್ಲ.',
                ),
              ),
            if (cap != null)
              Text(
                '${_label('Active deliveries', 'सक्रिय डिलीवरी', 'ಸಕ್ರಿಯ ವಿತರಣೆಗಳು')}: ${data['active_delivery_count']} / $cap',
              ),
            if (error != null)
              Text(
                error!,
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
          ],
        ),
      );
    },
  );
}
