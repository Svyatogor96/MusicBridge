import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../models/transfer.dart';
import '../services/api_client.dart';

final historyProvider = FutureProvider<List<Transfer>>((ref) async {
  final api = ref.watch(apiClientProvider);
  return api.getTransferHistory();
});

class HistoryScreen extends ConsumerWidget {
  const HistoryScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final historyAsync = ref.watch(historyProvider);
    final theme = Theme.of(context);

    return Scaffold(
      appBar: AppBar(
        leading: IconButton(
          icon: const Icon(Icons.arrow_back),
          onPressed: () => context.go('/'),
        ),
        title: const Text('История переносов'),
        actions: [
          IconButton(
            icon: const Icon(Icons.refresh),
            onPressed: () => ref.invalidate(historyProvider),
          ),
        ],
      ),
      body: historyAsync.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (error, _) => Center(
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Icon(Icons.error_outline,
                  size: 64, color: theme.colorScheme.error),
              const SizedBox(height: 16),
              Text('Ошибка загрузки', style: theme.textTheme.titleLarge),
              const SizedBox(height: 8),
              Text(error.toString()),
              const SizedBox(height: 16),
              ElevatedButton(
                onPressed: () => ref.invalidate(historyProvider),
                child: const Text('Повторить'),
              ),
            ],
          ),
        ),
        data: (transfers) {
          if (transfers.isEmpty) {
            return Center(
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  Icon(Icons.history,
                      size: 64,
                      color: theme.colorScheme.onSurfaceVariant),
                  const SizedBox(height: 16),
                  Text('Нет переносов',
                      style: theme.textTheme.titleLarge),
                  const SizedBox(height: 8),
                  Text(
                    'Здесь будет история ваших переносов',
                    style: theme.textTheme.bodyMedium?.copyWith(
                      color: theme.colorScheme.onSurfaceVariant,
                    ),
                  ),
                ],
              ),
            );
          }

          return ListView.builder(
            padding: const EdgeInsets.all(16),
            itemCount: transfers.length,
            itemBuilder: (context, index) {
              return _TransferHistoryTile(transfer: transfers[index]);
            },
          );
        },
      ),
    );
  }
}

class _TransferHistoryTile extends StatelessWidget {
  final Transfer transfer;

  const _TransferHistoryTile({required this.transfer});

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    final statusColor = switch (transfer.status) {
      'completed' => Colors.green,
      'failed' => Colors.red,
      'running' => Colors.blue,
      _ => Colors.grey,
    };

    final statusIcon = switch (transfer.status) {
      'completed' => Icons.check_circle,
      'failed' => Icons.error,
      'running' => Icons.sync,
      _ => Icons.schedule,
    };

    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(statusIcon, color: statusColor, size: 20),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    '${_providerName(transfer.sourceProvider)} → ${_providerName(transfer.targetProvider)}',
                    style: theme.textTheme.titleSmall,
                  ),
                ),
                Container(
                  padding:
                      const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
                  decoration: BoxDecoration(
                    color: statusColor.withAlpha(30),
                    borderRadius: BorderRadius.circular(8),
                  ),
                  child: Text(
                    _statusLabel(transfer.status),
                    style: theme.textTheme.labelSmall?.copyWith(
                      color: statusColor,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 8),
            Row(
              children: [
                Text('${transfer.type == 'liked' ? 'Избранное' : 'Плейлист'}',
                    style: theme.textTheme.bodySmall),
                const Spacer(),
                Text(
                  '${transfer.matched}/${transfer.totalTracks} треков',
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
            if (transfer.totalTracks > 0) ...[
              const SizedBox(height: 8),
              ClipRRect(
                borderRadius: BorderRadius.circular(4),
                child: LinearProgressIndicator(
                  value: transfer.successRate,
                  minHeight: 4,
                  backgroundColor: Colors.red.withAlpha(30),
                  color: Colors.green,
                ),
              ),
            ],
            const SizedBox(height: 4),
            Text(
              _formatDate(transfer.createdAt),
              style: theme.textTheme.labelSmall?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            ),
          ],
        ),
      ),
    );
  }

  String _providerName(String provider) {
    return switch (provider) {
      'yandex' => 'Яндекс',
      'spotify' => 'Spotify',
      _ => provider,
    };
  }

  String _statusLabel(String status) {
    return switch (status) {
      'completed' => 'Завершён',
      'failed' => 'Ошибка',
      'running' => 'В процессе',
      'pending' => 'Ожидание',
      _ => status,
    };
  }

  String _formatDate(DateTime date) {
    return '${date.day.toString().padLeft(2, '0')}.${date.month.toString().padLeft(2, '0')}.${date.year} '
        '${date.hour.toString().padLeft(2, '0')}:${date.minute.toString().padLeft(2, '0')}';
  }
}
