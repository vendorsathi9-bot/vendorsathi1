import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/features/catalogue/catalogue_controller.dart';
import 'package:vendor_agent_app/features/catalogue/catalogue_models.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

/// Browse-only category selector. Categories are admin-managed and global;
/// there is no create, edit or delete action in the vendor app.
class CategoryPickerSheet extends ConsumerStatefulWidget {
  const CategoryPickerSheet({super.key, this.selectedId});

  final String? selectedId;

  @override
  ConsumerState<CategoryPickerSheet> createState() =>
      _CategoryPickerSheetState();
}

class _CategoryPickerSheetState extends ConsumerState<CategoryPickerSheet> {
  final _search = TextEditingController();
  String _query = '';

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final categories = ref.watch(catalogueControllerProvider).categories;
    final normalized = _query.trim().toLowerCase();
    final visible =
        categories.where((category) {
          if (!category.active) return false;
          if (normalized.isEmpty) return true;
          return category.name.toLowerCase().contains(normalized) ||
              category.slug.toLowerCase().contains(normalized);
        }).toList()..sort((a, b) {
          final byOrder = a.sortOrder.compareTo(b.sortOrder);
          return byOrder != 0
              ? byOrder
              : a.name.toLowerCase().compareTo(b.name.toLowerCase());
        });

    return SafeArea(
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            Semantics(
              header: true,
              child: Text(
                l10n.categoryBrowserTitle,
                style: Theme.of(context).textTheme.titleLarge,
              ),
            ),
            const SizedBox(height: 12),
            TextField(
              key: const Key('category-search-field'),
              controller: _search,
              onChanged: (value) => setState(() => _query = value),
              decoration: InputDecoration(
                labelText: l10n.categorySearchHint,
                prefixIcon: const Icon(Icons.search),
              ),
            ),
            const SizedBox(height: 12),
            Flexible(
              child: visible.isEmpty
                  ? Semantics(
                      liveRegion: true,
                      child: Padding(
                        padding: const EdgeInsets.symmetric(vertical: 32),
                        child: Text(
                          key: const Key('category-browser-empty'),
                          l10n.categoryBrowserEmpty,
                          textAlign: TextAlign.center,
                        ),
                      ),
                    )
                  : ListView.separated(
                      shrinkWrap: true,
                      itemCount: visible.length,
                      separatorBuilder: (_, _) => const Divider(height: 1),
                      itemBuilder: (context, index) =>
                          _categoryTile(l10n, visible[index]),
                    ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _categoryTile(AppLocalizations l10n, CatalogueCategory category) {
    final selected = category.id == widget.selectedId;
    return ListTile(
      key: ValueKey('category-option-${category.id}'),
      selected: selected,
      leading: Icon(selected ? Icons.check_circle : Icons.circle_outlined),
      title: Text(category.name),
      subtitle: (category.description ?? '').isEmpty
          ? null
          : Text(category.description!),
      onTap: () => Navigator.of(context).pop<CatalogueCategory>(category),
    );
  }
}
