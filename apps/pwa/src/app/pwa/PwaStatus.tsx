import { useRef, useState, useSyncExternalStore } from 'react';

import { Alert, Button, Group, Notification, Stack } from '@mantine/core';
import { IconRefresh, IconWifiOff } from '@tabler/icons-react';
import { useRegisterSW } from 'virtual:pwa-register/react';

import { useCheck } from '@/features/check';

function subscribeOnline(listener: () => void) {
  window.addEventListener('online', listener);
  window.addEventListener('offline', listener);
  return () => {
    window.removeEventListener('online', listener);
    window.removeEventListener('offline', listener);
  };
}

export function PwaStatus() {
  const { busy: checking, photo, allowance } = useCheck();
  const busy = checking || allowance.claiming;
  const online = useSyncExternalStore(
    subscribeOnline,
    () => navigator.onLine,
    () => true,
  );
  const [updateFailed, setUpdateFailed] = useState(false);
  const [updating, setUpdating] = useState(false);
  const requestedHere = useRef(false);
  const activated = useRef(false);
  const {
    needRefresh: [needRefresh, setNeedRefresh],
    updateServiceWorker,
  } = useRegisterSW({
    onNeedReload() {
      // Activation is shared by the site and PWA. Reload only the window that asked.
      activated.current = true;
      if (requestedHere.current) window.location.reload();
    },
  });

  if (online && !needRefresh && !updateFailed) return null;

  return (
    <Stack gap="md" aria-live="polite">
      {!online && (
        <Alert color="eco" title="Нет подключения к сети" icon={<IconWifiOff size={20} />}>
          Для отправки фото и получения анализа понадобится интернет.
        </Alert>
      )}
      {needRefresh && (
        <Alert color="eco" title="Доступна новая версия" icon={<IconRefresh size={20} />}>
          {busy
            ? 'Обновить приложение можно после завершения операции.'
            : photo
              ? 'При обновлении выбранное фото будет удалено.'
              : 'Обновление перезагрузит приложение.'}
          <Group mt="md" gap="sm">
            <Button
              size="sm"
              loading={updating}
              disabled={busy}
              onClick={() => {
                if (activated.current) {
                  window.location.reload();
                  return;
                }
                requestedHere.current = true;
                setUpdateFailed(false);
                setUpdating(true);
                void updateServiceWorker(true)
                  .catch(() => {
                    requestedHere.current = false;
                    setUpdateFailed(true);
                  })
                  .finally(() => setUpdating(false));
              }}
            >
              Обновить
            </Button>
            <Button
              size="sm"
              variant="subtle"
              disabled={updating}
              onClick={() => {
                setNeedRefresh(false);
                setUpdateFailed(false);
              }}
            >
              Позже
            </Button>
          </Group>
        </Alert>
      )}
      {updateFailed && (
        <Notification withCloseButton={false} color="red" title="Не удалось обновить приложение">
          Проверьте соединение и повторите попытку.
        </Notification>
      )}
    </Stack>
  );
}
