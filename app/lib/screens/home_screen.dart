import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../providers/auth_provider.dart';
import '../providers/transfer_provider.dart';

class HomeScreen extends ConsumerWidget {
  const HomeScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final auth = ref.watch(authStateProvider);
    final transfer = ref.watch(transferProvider);
    final theme = Theme.of(context);

    return Scaffold(
      appBar: AppBar(
        title: const Text('MusicBridge'),
        actions: [
          IconButton(
            icon: const Icon(Icons.history),
            tooltip: 'История переносов',
            onPressed: () => context.go('/history'),
          ),
          IconButton(
            icon: const Icon(Icons.logout),
            tooltip: 'Выйти',
            onPressed: () async {
              await ref.read(authStateProvider.notifier).logout();
              if (context.mounted) context.go('/auth');
            },
          ),
        ],
      ),
      body: SingleChildScrollView(
        padding: const EdgeInsets.all(24),
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 600),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                _buildDirectionCard(context, ref, transfer, theme),
                const SizedBox(height: 24),
                _buildTransferTypeCard(context, ref, transfer, theme),
                const SizedBox(height: 24),
                _buildStatusCard(context, auth, theme),
                const SizedBox(height: 32),
                Row(
                  children: [
                    Expanded(
                      child: FilledButton.icon(
                        onPressed: auth.bothConnected
                            ? () {
                                ref.read(transferProvider.notifier).loadPreview();
                                context.go('/preview');
                              }
                            : null,
                        icon: const Icon(Icons.preview),
                        label: const Text('Предпросмотр'),
                      ),
                    ),
                    const SizedBox(width: 16),
                    Expanded(
                      child: OutlinedButton.icon(
                        onPressed: auth.bothConnected
                            ? () => context.go('/export')
                            : null,
                        icon: const Icon(Icons.download),
                        label: const Text('Экспорт'),
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildDirectionCard(
    BuildContext context,
    WidgetRef ref,
    TransferState transfer,
    ThemeData theme,
  ) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Направление переноса',
                style: theme.textTheme.titleMedium),
            const SizedBox(height: 20),
            Row(
              children: [
                Expanded(child: _providerChip(transfer.sourceProvider, theme)),
                Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 12),
                  child: IconButton.filled(
                    onPressed: () =>
                        ref.read(transferProvider.notifier).swapDirection(),
                    icon: const Icon(Icons.swap_horiz),
                    tooltip: 'Поменять направление',
                  ),
                ),
                Expanded(child: _providerChip(transfer.targetProvider, theme)),
              ],
            ),
          ],
        ),
      ),
    );
  }

  Widget _providerChip(String provider, ThemeData theme) {
    final isYandex = provider == 'yandex';
    return Container(
      padding: const EdgeInsets.symmetric(vertical: 16, horizontal: 12),
      decoration: BoxDecoration(
        color: (isYandex ? const Color(0xFFFFCC00) : const Color(0xFF1DB954))
            .withAlpha(25),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(
          color: isYandex ? const Color(0xFFFFCC00) : const Color(0xFF1DB954),
          width: 1.5,
        ),
      ),
      child: Column(
        children: [
          Icon(
            isYandex ? Icons.library_music : Icons.headphones,
            size: 32,
            color: isYandex ? const Color(0xFFFFCC00) : const Color(0xFF1DB954),
          ),
          const SizedBox(height: 8),
          Text(
            isYandex ? 'Яндекс Музыка' : 'Spotify',
            style: theme.textTheme.bodyMedium?.copyWith(
              fontWeight: FontWeight.w600,
            ),
            textAlign: TextAlign.center,
          ),
        ],
      ),
    );
  }

  Widget _buildTransferTypeCard(
    BuildContext context,
    WidgetRef ref,
    TransferState transfer,
    ThemeData theme,
  ) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Что переносить', style: theme.textTheme.titleMedium),
            const SizedBox(height: 16),
            SegmentedButton<String>(
              segments: const [
                ButtonSegment(
                  value: 'liked',
                  label: Text('Избранное'),
                  icon: Icon(Icons.favorite),
                ),
                ButtonSegment(
                  value: 'playlist',
                  label: Text('Плейлист'),
                  icon: Icon(Icons.playlist_play),
                ),
              ],
              selected: {transfer.transferType},
              onSelectionChanged: (value) {
                ref
                    .read(transferProvider.notifier)
                    .setTransferType(value.first);
              },
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildStatusCard(
      BuildContext context, AuthState auth, ThemeData theme) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Подключения', style: theme.textTheme.titleMedium),
            const SizedBox(height: 16),
            _statusRow('Яндекс Музыка', auth.yandexConnected, theme),
            const SizedBox(height: 8),
            _statusRow('Spotify', auth.spotifyConnected, theme),
            if (!auth.bothConnected) ...[
              const SizedBox(height: 16),
              TextButton.icon(
                onPressed: () => GoRouter.of(context).go('/auth'),
                icon: const Icon(Icons.link),
                label: const Text('Подключить сервисы'),
              ),
            ],
          ],
        ),
      ),
    );
  }

  Widget _statusRow(String name, bool connected, ThemeData theme) {
    return Row(
      children: [
        Icon(
          connected ? Icons.check_circle : Icons.cancel,
          color: connected ? Colors.green : Colors.red,
          size: 20,
        ),
        const SizedBox(width: 8),
        Text(name, style: theme.textTheme.bodyMedium),
        const Spacer(),
        Text(
          connected ? 'Подключено' : 'Не подключено',
          style: theme.textTheme.bodySmall?.copyWith(
            color: connected
                ? Colors.green
                : theme.colorScheme.onSurfaceVariant,
          ),
        ),
      ],
    );
  }
}
