import 'dart:math';

String newIdempotencyKey(String prefix) {
  final now = DateTime.now().microsecondsSinceEpoch;
  final random = Random.secure().nextInt(1 << 32).toRadixString(16);
  return '$prefix-$now-$random';
}
