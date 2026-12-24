import { useState } from 'react';

import { Alert, Button, Modal, Paper, Stack, Title } from '@mantine/core';
import { useNetwork } from '@mantine/hooks';
import { IconBrandVk } from '@tabler/icons-react';
import { Link } from 'react-router';

import { ProfileConflict, useProfile } from '@/entities/profile';
import type { DemoProvider } from '@/entities/profile';

export function ProviderIcon({ provider }: { provider: DemoProvider }) {
  if (provider === 'vk') return <IconBrandVk size={24} aria-hidden="true" />;
  return (
    <svg width="22" height="22" viewBox="0 0 24 24" aria-hidden="true">
      <circle cx="12" cy="12" r="12" fill="#fc3f1d" />
      <path
        fill="white"
        d="M16.4 4.5v15h-2.6V6.6h-1.2c-2.1 0-3.1 1-3.1 2.5 0 1.6.7 2.4 2.3 3.5l1.3.9-4 6H6.2l3.6-5.4C7.9 12.7 6.9 11.4 6.9 9.2c0-2.9 2-4.7 5.7-4.7z"
      />
    </svg>
  );
}

function useLogin(onSuccess?: () => void) {
  const { data: profile, legacy, provider, refetch, update, isPending } = useProfile();
  const { online } = useNetwork();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  async function login(method: DemoProvider) {
    if (busy || provider !== 'guest') return;
    setBusy(true);
    setError('');
    try {
      await update({
        action: 'login',
        provider: method,
        value: legacy && profile ? profile : undefined,
      });
      onSuccess?.();
    } catch (reason) {
      if (reason instanceof ProfileConflict) await refetch();
      setError('Не удалось войти. Попробуйте ещё раз.');
    } finally {
      setBusy(false);
    }
  }

  return {
    busy,
    error,
    online,
    isPending,
    provider,
    refetch,
    login,
    clearError: () => setError(''),
  };
}

function LoginOptions({
  busy,
  error,
  online,
  isPending,
  provider,
  refetch,
  login,
}: ReturnType<typeof useLogin>) {
  return (
    <Stack gap="sm" aria-busy={busy}>
      {(['vk', 'yandex'] as const).map((method) => (
        <Button
          key={method}
          variant="light"
          leftSection={<ProviderIcon provider={method} />}
          disabled={busy || !online || isPending || !provider}
          onClick={() => void login(method)}
        >
          {method === 'vk' ? 'Войти через VK' : 'Войти через Яндекс'}
        </Button>
      ))}
      {!online ? (
        <Alert color="orange">Для входа нужен интернет.</Alert>
      ) : !isPending && !provider ? (
        <Button variant="default" onClick={() => void refetch()}>
          Повторить
        </Button>
      ) : (
        error && <Alert color="red">{error}</Alert>
      )}
    </Stack>
  );
}

export function LoginScreen() {
  const login = useLogin();
  return (
    <Paper p="md" radius="lg" w="100%" maw={400} m="auto">
      <Stack gap="md">
        <Title order={1} size="h3">
          Войти в профиль
        </Title>
        <LoginOptions {...login} />
        <Button component={Link} to="/" variant="subtle">
          К анализу состава
        </Button>
      </Stack>
    </Paper>
  );
}

export function LoginDialog({ opened, onClose }: { opened: boolean; onClose: () => void }) {
  const login = useLogin(onClose);
  const { busy, provider } = login;
  return (
    <Modal
      title="Войти в профиль"
      opened={opened && (busy || provider === 'guest' || !provider)}
      onClose={() => !busy && onClose()}
      onExitTransitionEnd={() => {
        login.clearError();
        if (opened) onClose();
      }}
      closeButtonProps={{ 'aria-label': 'Закрыть', disabled: busy }}
      centered
      size="sm"
    >
      <LoginOptions {...login} />
    </Modal>
  );
}
