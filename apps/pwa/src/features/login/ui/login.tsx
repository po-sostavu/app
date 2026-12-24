import { useState } from 'react';

import { Alert, Button, Modal, Paper, Stack, Text, Title } from '@mantine/core';
import { useNetwork } from '@mantine/hooks';
import { IconBrandVk } from '@tabler/icons-react';

import { useProfile } from '@/entities/profile';
import type { DemoProvider } from '@/entities/profile';

import { record } from '@/shared/analytics';
import { useNotify } from '@/shared/ui';

function ProviderIcon({ provider }: { provider: DemoProvider }) {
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
  const { provider, refetch, update, isPending } = useProfile();
  const { online } = useNetwork();
  const [busy, setBusy] = useState(false);
  const notify = useNotify();

  async function login(method: DemoProvider) {
    if (busy || provider !== 'guest') return;
    setBusy(true);
    try {
      await update({
        action: 'login',
        provider: method,
      });
      record({ kind: 'login_succeeded' });
      notify('success', 'Вы вошли в профиль');
      onSuccess?.();
    } catch {
      await refetch();
      notify('error', 'Не удалось войти. Попробуйте ещё раз.');
    } finally {
      setBusy(false);
    }
  }

  return {
    busy,
    online,
    isPending,
    provider,
    refetch,
    login,
  };
}

function LoginOptions({
  busy,
  online,
  isPending,
  provider,
  refetch,
  login,
}: ReturnType<typeof useLogin>) {
  return (
    <Stack gap="sm" aria-busy={busy}>
      <Text size="sm">
        Это демовход. Каждый раз вы получаете новый профиль и 10 бесплатных проверок. Настройки и
        пакеты с прошлого входа не переносятся.
      </Text>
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
      ) : null}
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
