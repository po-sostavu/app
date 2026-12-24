import { useState } from 'react';
import type { Ref } from 'react';

import { Alert, Button, Group, Modal, Stack } from '@mantine/core';
import { useNetwork } from '@mantine/hooks';
import { IconBrandVk } from '@tabler/icons-react';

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

export function LoginOptions({
  disabled,
  onLogin,
  firstButton,
}: {
  disabled: boolean;
  onLogin: (provider: DemoProvider) => void;
  firstButton?: Ref<HTMLButtonElement>;
}) {
  return (
    <Group grow wrap="nowrap" gap="sm">
      {(['vk', 'yandex'] as const).map((provider) => (
        <Button
          key={provider}
          ref={provider === 'vk' ? firstButton : undefined}
          px="xs"
          variant="light"
          leftSection={<ProviderIcon provider={provider} />}
          disabled={disabled}
          onClick={() => onLogin(provider)}
        >
          {provider === 'vk' ? 'VK' : 'Яндекс'}
        </Button>
      ))}
    </Group>
  );
}

export function LoginDialog({ opened, onClose }: { opened: boolean; onClose: () => void }) {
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
      onClose();
    } catch (reason) {
      if (reason instanceof ProfileConflict) await refetch();
      setError('Не удалось войти. Попробуйте ещё раз.');
    } finally {
      setBusy(false);
    }
  }

  return (
    <Modal
      title="Войти в профиль"
      opened={opened && (busy || provider === 'guest' || !provider)}
      onClose={() => !busy && onClose()}
      onExitTransitionEnd={() => {
        setError('');
        if (opened) onClose();
      }}
      closeButtonProps={{ 'aria-label': 'Закрыть', disabled: busy }}
      centered
      size="sm"
    >
      <Stack gap="sm" aria-busy={busy}>
        <LoginOptions
          disabled={busy || !online || isPending || !provider}
          onLogin={(method) => void login(method)}
        />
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
    </Modal>
  );
}
