class CreditAccount {
  final String id;
  final String vendorId;
  final String customerUserId;
  final String creditLimit;
  final String outstandingBalance;
  final bool approved;

  const CreditAccount({
    required this.id,
    required this.vendorId,
    required this.customerUserId,
    required this.creditLimit,
    required this.outstandingBalance,
    required this.approved,
  });

  factory CreditAccount.fromJson(Map<String, dynamic> json) {
    return CreditAccount(
      id: json['id'] as String,
      vendorId: json['vendor_id'] as String,
      customerUserId: json['customer_user_id'] as String,
      creditLimit: json['credit_limit'] as String,
      outstandingBalance: json['outstanding_balance'] as String,
      approved: json['approved'] as bool? ?? false,
    );
  }
}

class CreditSummary {
  final String totalCreditLimit;
  final String totalOutstanding;
  final int approvedCustomers;
  final int pendingApprovals;

  const CreditSummary({
    required this.totalCreditLimit,
    required this.totalOutstanding,
    required this.approvedCustomers,
    required this.pendingApprovals,
  });

  factory CreditSummary.fromJson(Map<String, dynamic> json) {
    return CreditSummary(
      totalCreditLimit: json['total_credit_limit'] as String,
      totalOutstanding: json['total_outstanding'] as String,
      approvedCustomers: (json['approved_customers'] as num?)?.toInt() ?? 0,
      pendingApprovals: (json['pending_approvals'] as num?)?.toInt() ?? 0,
    );
  }
}

class CreditAccountList {
  final List<CreditAccount> accounts;
  final String? cursor;

  const CreditAccountList({required this.accounts, this.cursor});

  factory CreditAccountList.fromJson(Map<String, dynamic> json) {
    final raw = json['accounts'] as List<dynamic>? ?? const [];
    final cursor = json['cursor'] as String?;
    return CreditAccountList(
      accounts: raw
          .map((a) => CreditAccount.fromJson(a as Map<String, dynamic>))
          .toList(),
      cursor: cursor != null && cursor.isNotEmpty ? cursor : null,
    );
  }
}
