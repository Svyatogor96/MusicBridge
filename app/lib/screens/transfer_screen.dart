import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../providers/transfer_provider.dart';

class TransferScreen extends ConsumerWidget {
  const TransferScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(transferProvider);
    final transfer = state.currentTransfer;
    final theme = Theme.of(context);

    return Scaffold(
      appBar: AppBar(
        title: const Text('Перенос'),
        automaticallyImplyLeading: false,
      ),
      body: Center(
        child: Padding(
          padding: const EdgeInsets.all(32),
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 480),
            child: Column(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                if (transfer == null || transfer.isRunning) ...[
                  const SizedBox(
                    width: 120,
                    height: 120,
                    child: CircularProgressIndicator(strokeWidth: 6),
                  ),
                  const SizedBox(height: 32),
                  Text(
                    'Перенос треков...',
                    style: theme.textTheme.headlineSmall,
                  ),
                  if (transfer != null) ...[
                    const SizedBox(height: 16),
                    LinearProgressIndicator(
                      value: transfer.totalTracks > 0
                          ? (transfer.matched + transfer.failed) /
                              transfer.totalTracks
                          : null,
                    ),
                    const SizedBox(height: 8),
                    Text(
                      '${transfer.matched + transfer.failed} / ${transfer.totalTracks}',
                      style: theme.textTheme.bodyLarge,
                    ),
                  ],
                ] else if (transfer.isCompleted) ...[
                  Icon(
                    Icons.check_circle_outline,
                    size: 120,
                    color: Colors.green.shade400,
                  ),
                  const SizedBox(height: 24),
                  Text(
                    'Перенос завершён!',
                    style: theme.textTheme.headlineSmall,
                  ),
                  const SizedBox(height: 24),
                  _buildResultCard(theme, transfer.matched, transfer.failed,
                      transfer.totalTracks),
                  if (transfer.errorMessage != null &&
                      transfer.errorMessage!.isNotEmpty) ...[
                    const SizedBox(height: 16),
                    Card(
                      color: theme.colorScheme.errorContainer,
                      child: Padding(
                        padding: const EdgeInsets.all(12),
                        child: Row(
                          children: [
                            Icon(Icons.warning_amber,
                                color: theme.colorScheme.error),
                            const SizedBox(width: 8),
                            Expanded(
                              child: Text(
                                transfer.errorMessage!,
                                style: TextStyle(
                                    color:
                                        theme.colorScheme.onErrorContainer),
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  ],
                ] else if (transfer.isFailed) ...[
                  Icon(
                    Icons.error_outline,
                    size: 120,
                    color: theme.colorScheme.error,
                  ),
                  const SizedBox(height: 24),
                  Text(
                    'Ошибка переноса',
                    style: theme.textTheme.headlineSmall,
                  ),
                  const SizedBox(height: 12),
                  if (transfer.errorMessage != null)
                    Text(
                      transfer.errorMessage!,
                      textAlign: TextAlign.center,
                      style: theme.textTheme.bodyMedium?.copyWith(
                        color: theme.colorScheme.error,
                      ),
                    ),
                ],
                const SizedBox(height: 32),
                if (transfer != null && !transfer.isRunning) ...[
                  SizedBox(
                    width: double.infinity,
                    child: FilledButton.icon(
                      onPressed: () => context.go('/'),
                      icon: const Icon(Icons.home),
                      label: const Text('На главную'),
                    ),
                  ),
                  const SizedBox(height: 12),
                  SizedBox(
                    width: double.infinity,
                    child: OutlinedButton.icon(
                      onPressed: () => context.go('/export'),
                      icon: const Icon(Icons.download),
                      label: const Text('Экспортировать результат'),
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildResultCard(
      ThemeData theme, int matched, int failed, int total) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          children: [
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceAround,
              children: [
                _resultColumn(theme, 'Всего', total, null),
                _resultColumn(theme, 'Перенесено', matched, Colors.green),
                _resultColumn(theme, 'Не найдено', failed, Colors.red),
              ],
            ),
            const SizedBox(height: 16),
            ClipRRect(
              borderRadius: BorderRadius.circular(8),
              child: LinearProgressIndicator(
                value: total > 0 ? matched / total : 0,
                minHeight: 8,
                backgroundColor: Colors.red.withAlpha(40),
                color: Colors.green,
              ),
            ),
            const SizedBox(height: 8),
            Text(
              total > 0
                  ? '${(matched / total * 100).toInt()}% успешно'
                  : '0%',
              style: theme.textTheme.bodyMedium?.copyWith(
                fontWeight: FontWeight.w600,
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _resultColumn(
      ThemeData theme, String label, int value, Color? color) {
    return Column(
      children: [
        Text(
          value.toString(),
          style: theme.textTheme.headlineMedium?.copyWith(
            color: color,
            fontWeight: FontWeight.bold,
          ),
        ),
        Text(label, style: theme.textTheme.bodySmall),
      ],
    );
  }
}
