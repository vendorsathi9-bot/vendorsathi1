import 'package:customer_app/app/theme/app_theme.dart';
import 'package:flutter/material.dart';

enum AppStatusTone { neutral, success, warning, danger, info, brand }

/// Small status label that always pairs colour with text, never colour alone.
class AppStatusPill extends StatelessWidget {
  const AppStatusPill({
    super.key,
    required this.label,
    this.tone = AppStatusTone.neutral,
    this.icon,
  });

  final String label;
  final AppStatusTone tone;
  final IconData? icon;

  @override
  Widget build(BuildContext context) {
    final (foreground, background, border) = switch (tone) {
      AppStatusTone.success => (
        CustomerColors.success,
        CustomerColors.success.withValues(alpha: 0.10),
        CustomerColors.success.withValues(alpha: 0.28),
      ),
      AppStatusTone.warning => (
        CustomerColors.warning,
        CustomerColors.warning.withValues(alpha: 0.10),
        CustomerColors.warning.withValues(alpha: 0.28),
      ),
      AppStatusTone.danger => (
        CustomerColors.errorStrong,
        CustomerColors.errorStrong.withValues(alpha: 0.08),
        CustomerColors.errorStrong.withValues(alpha: 0.26),
      ),
      AppStatusTone.info => (
        CustomerColors.info,
        CustomerColors.info.withValues(alpha: 0.08),
        CustomerColors.info.withValues(alpha: 0.24),
      ),
      AppStatusTone.brand => (
        CustomerColors.primaryDeep,
        CustomerColors.primarySoft,
        CustomerColors.primarySoft,
      ),
      AppStatusTone.neutral => (
        CustomerColors.muted,
        CustomerColors.surfaceSubtle,
        CustomerColors.outline,
      ),
    };

    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x2,
        vertical: AppSpacing.x1,
      ),
      decoration: BoxDecoration(
        color: background,
        borderRadius: BorderRadius.circular(AppRadius.chip),
        border: Border.all(color: border),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          if (icon != null) ...<Widget>[
            Icon(icon, size: 14, color: foreground),
            const SizedBox(width: 4),
          ],
          Text(
            label,
            style: Theme.of(context).textTheme.labelSmall
                ?.copyWith(color: foreground, fontWeight: FontWeight.w600),
          ),
        ],
      ),
    );
  }
}

class AppSectionHeader extends StatelessWidget {
  const AppSectionHeader({
    super.key,
    required this.title,
    this.actionLabel,
    this.onAction,
    this.icon,
  });

  final String title;
  final String? actionLabel;
  final VoidCallback? onAction;
  final IconData? icon;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: <Widget>[
        if (icon != null) ...<Widget>[
          Icon(icon, size: 20, color: CustomerColors.primaryDeep),
          const SizedBox(width: AppSpacing.x2),
        ],
        Expanded(
          child: Semantics(
            header: true,
            child: Text(title, style: Theme.of(context).textTheme.titleMedium
                ?.copyWith(color: CustomerColors.charcoal)),
          ),
        ),
        if (actionLabel != null && onAction != null)
          TextButton(onPressed: onAction, child: Text(actionLabel!)),
      ],
    );
  }
}

/// Bordered surface used instead of heavy elevation.
class AppSurfaceCard extends StatelessWidget {
  const AppSurfaceCard({
    super.key,
    required this.child,
    this.onTap,
    this.padding = const EdgeInsets.all(AppSpacing.x4),
    this.semanticLabel,
    this.borderColor,
  });

  final Widget child;
  final VoidCallback? onTap;
  final EdgeInsetsGeometry padding;
  final String? semanticLabel;
  final Color? borderColor;

  @override
  Widget build(BuildContext context) {
    final content = Padding(padding: padding, child: child);
    return Material(
      color: CustomerColors.white,
      clipBehavior: Clip.antiAlias,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadius.card),
        side: BorderSide(color: borderColor ?? CustomerColors.outline),
      ),
      child: onTap == null
          ? content
          : InkWell(
              onTap: onTap,
              child: Semantics(
                button: true,
                label: semanticLabel,
                child: content,
              ),
            ),
    );
  }
}

/// Icon-only action with a required accessible label and 48dp target.
class AppIconAction extends StatelessWidget {
  const AppIconAction({
    super.key,
    required this.icon,
    required this.label,
    required this.onPressed,
    this.badgeCount,
  });

  final IconData icon;
  final String label;
  final VoidCallback onPressed;
  final int? badgeCount;

  @override
  Widget build(BuildContext context) {
    final badge = badgeCount ?? 0;
    return IconButton(
      onPressed: onPressed,
      tooltip: label,
      icon: Badge(
        isLabelVisible: badge > 0,
        label: Text(badge > 99 ? '99+' : '$badge'),
        child: Icon(icon),
      ),
    );
  }
}

class AppInfoRow extends StatelessWidget {
  const AppInfoRow({
    super.key,
    required this.label,
    required this.value,
    this.bold = false,
    this.valueColor,
  });

  final String label;
  final String value;
  final bool bold;
  final Color? valueColor;

  @override
  Widget build(BuildContext context) {
    final base = bold
        ? Theme.of(context).textTheme.titleSmall
        : Theme.of(context).textTheme.bodyMedium;
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x1),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Expanded(
            child: Text(
              label,
              style: Theme.of(context).textTheme.bodyMedium
                  ?.copyWith(color: CustomerColors.muted),
            ),
          ),
          const SizedBox(width: AppSpacing.x3),
          Flexible(
            flex: 2,
            child: Text(
              value,
              textAlign: TextAlign.right,
              style: base?.copyWith(
                fontWeight: bold ? FontWeight.w700 : FontWeight.w500,
                color: valueColor,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class AppSkeletonBox extends StatelessWidget {
  const AppSkeletonBox({
    super.key,
    this.width,
    this.height = 16,
    this.radius = AppRadius.thumbnail,
  });

  final double? width;
  final double height;
  final double radius;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: width,
      height: height,
      decoration: BoxDecoration(
        color: CustomerColors.outline.withValues(alpha: 0.55),
        borderRadius: BorderRadius.circular(radius),
      ),
    );
  }
}

/// Skeleton list that mirrors the geometry of real content cards.
class AppListSkeleton extends StatelessWidget {
  const AppListSkeleton({super.key, this.rows = 4});

  final int rows;

  @override
  Widget build(BuildContext context) {
    return ListView.separated(
      padding: const EdgeInsets.all(AppSpacing.x4),
      itemCount: rows,
      separatorBuilder: (_, _) => const SizedBox(height: AppSpacing.x3),
      itemBuilder: (_, _) => const AppSurfaceCard(
        child: Row(
          children: <Widget>[
            AppSkeletonBox(width: 64, height: 64, radius: AppRadius.thumbnail),
            SizedBox(width: AppSpacing.x3),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  AppSkeletonBox(width: 160),
                  SizedBox(height: AppSpacing.x2),
                  AppSkeletonBox(width: 110, height: 12),
                  SizedBox(height: AppSpacing.x2),
                  AppSkeletonBox(width: 80, height: 12),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Quantity stepper with labelled controls and a visible value.
class AppQuantityStepper extends StatelessWidget {
  const AppQuantityStepper({
    super.key,
    required this.quantity,
    required this.onDecrease,
    required this.onIncrease,
    required this.decreaseLabel,
    required this.increaseLabel,
    this.minimum = 1,
  });

  final int quantity;
  final VoidCallback onDecrease;
  final VoidCallback onIncrease;
  final String decreaseLabel;
  final String increaseLabel;
  final int minimum;

  @override
  Widget build(BuildContext context) {
    return Container(
      decoration: BoxDecoration(
        border: Border.all(color: CustomerColors.outline),
        borderRadius: BorderRadius.circular(AppRadius.button),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          IconButton(
            onPressed: quantity > minimum ? onDecrease : null,
            tooltip: decreaseLabel,
            visualDensity: VisualDensity.compact,
            icon: const Icon(Icons.remove, size: 18),
          ),
          Semantics(
            liveRegion: true,
            label: '$quantity',
            child: Text(
              '$quantity',
              style: Theme.of(context).textTheme.titleSmall,
            ),
          ),
          IconButton(
            onPressed: onIncrease,
            tooltip: increaseLabel,
            visualDensity: VisualDensity.compact,
            icon: const Icon(Icons.add, size: 18),
          ),
        ],
      ),
    );
  }
}

String moneyLabel(String amount) => '₹$amount';
