import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:url_launcher/url_launcher.dart';

import '../providers/auth_provider.dart';

class AuthScreen extends ConsumerStatefulWidget {
  const AuthScreen({super.key});

  @override
  ConsumerState<AuthScreen> createState() => _AuthScreenState();
}

class _AuthScreenState extends ConsumerState<AuthScreen> {
  final _codeController = TextEditingController();
  String? _currentProvider;

  @override
  void dispose() {
    _codeController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final auth = ref.watch(authStateProvider);
    final theme = Theme.of(context);

    return Scaffold(
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(32),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 480),
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  Icon(
                    Icons.music_note_rounded,
                    size: 80,
                    color: theme.colorScheme.primary,
                  ),
                  const SizedBox(height: 16),
                  Text(
                    'MusicBridge',
                    style: theme.textTheme.headlineLarge?.copyWith(
                      fontWeight: FontWeight.bold,
                    ),
                  ),
                  const SizedBox(height: 8),
                  Text(
                    'Перенос музыки между сервисами',
                    style: theme.textTheme.bodyLarge?.copyWith(
                      color: theme.colorScheme.onSurfaceVariant,
                    ),
                  ),
                  const SizedBox(height: 48),
                  if (!auth.isAuthenticated) ...[
                    SizedBox(
                      width: double.infinity,
                      child: ElevatedButton.icon(
                        onPressed: auth.isLoading
                            ? null
                            : () => ref.read(authStateProvider.notifier).register(),
                        icon: const Icon(Icons.person_add),
                        label: const Text('Начать'),
                      ),
                    ),
                  ] else ...[
                    _buildServiceCard(
                      context,
                      provider: 'yandex',
                      name: 'Яндекс Музыка',
                      icon: Icons.library_music,
                      color: const Color(0xFFFFCC00),
                      connected: auth.yandexConnected,
                    ),
                    const SizedBox(height: 16),
                    _buildServiceCard(
                      context,
                      provider: 'spotify',
                      name: 'Spotify',
                      icon: Icons.headphones,
                      color: const Color(0xFF1DB954),
                      connected: auth.spotifyConnected,
                    ),
                    const SizedBox(height: 32),
                    if (auth.bothConnected)
                      SizedBox(
                        width: double.infinity,
                        child: FilledButton.icon(
                          onPressed: () => context.go('/'),
                          icon: const Icon(Icons.arrow_forward),
                          label: const Text('Продолжить'),
                        ),
                      ),
                  ],
                  if (auth.error != null) ...[
                    const SizedBox(height: 16),
                    Text(
                      auth.error!,
                      style: TextStyle(color: theme.colorScheme.error),
                      textAlign: TextAlign.center,
                    ),
                  ],
                  if (auth.isLoading) ...[
                    const SizedBox(height: 16),
                    const CircularProgressIndicator(),
                  ],
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildServiceCard(
    BuildContext context, {
    required String provider,
    required String name,
    required IconData icon,
    required Color color,
    required bool connected,
  }) {
    final theme = Theme.of(context);

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          children: [
            Row(
              children: [
                CircleAvatar(
                  backgroundColor: color.withAlpha(40),
                  child: Icon(icon, color: color),
                ),
                const SizedBox(width: 16),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(name, style: theme.textTheme.titleMedium),
                      Text(
                        connected ? 'Подключено' : 'Не подключено',
                        style: theme.textTheme.bodySmall?.copyWith(
                          color: connected ? Colors.green : theme.colorScheme.onSurfaceVariant,
                        ),
                      ),
                    ],
                  ),
                ),
                if (connected)
                  const Icon(Icons.check_circle, color: Colors.green)
                else
                  OutlinedButton(
                    onPressed: () => _connectProvider(provider),
                    child: const Text('Подключить'),
                  ),
              ],
            ),
            if (_currentProvider == provider && !connected) ...[
              const SizedBox(height: 16),
              TextField(
                controller: _codeController,
                decoration: const InputDecoration(
                  labelText: 'Код авторизации',
                  hintText: 'Вставьте код из браузера',
                ),
              ),
              const SizedBox(height: 8),
              SizedBox(
                width: double.infinity,
                child: ElevatedButton(
                  onPressed: () => _submitCode(provider),
                  child: const Text('Подтвердить'),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }

  Future<void> _connectProvider(String provider) async {
    setState(() => _currentProvider = provider);
    try {
      final url = await ref.read(authStateProvider.notifier).getAuthUrl(provider);
      await launchUrl(Uri.parse(url), mode: LaunchMode.externalApplication);
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Ошибка: $e')),
        );
      }
    }
  }

  Future<void> _submitCode(String provider) async {
    final code = _codeController.text.trim();
    if (code.isEmpty) return;

    await ref.read(authStateProvider.notifier).handleCallback(provider, code);
    _codeController.clear();
    setState(() => _currentProvider = null);
  }
}
