import { useEffect, useState } from 'react';

import { Alert, Button, Group, Modal, Stack, Text, TextInput } from '@mantine/core';
import { IconCopy, IconShare } from '@tabler/icons-react';
import { useLocation, useNavigate } from 'react-router';

export type Share = { url: string; expires: string };

export function ShareDialog({ share, close }: { share: Share | null; close: () => void }) {
  const [status, setStatus] = useState('');
  return (
    <Modal
      title="Поделиться профилем"
      centered
      opened={!!share}
      onClose={() => {
        setStatus('');
        close();
      }}
      closeButtonProps={{ 'aria-label': 'Закрыть' }}
    >
      {share && (
        <Stack>
          <Text>
            По этой ссылке один человек сможет скопировать пожелания и ценовые категории. Лимиты и
            доступ к вашему профилю останутся у вас.
          </Text>
          <Text size="sm" c="dimmed">
            Ссылка действует 15 минут, до{' '}
            {new Date(share.expires).toLocaleTimeString('ru-RU', {
              hour: '2-digit',
              minute: '2-digit',
            })}
            . Новая ссылка или изменение профиля отменит эту.
          </Text>
          <TextInput
            label="Одноразовая ссылка"
            value={share.url}
            readOnly
            onFocus={(e) => e.currentTarget.select()}
          />
          <Button
            leftSection={<IconCopy size={18} />}
            onClick={async () => {
              try {
                await navigator.clipboard.writeText(share.url);
                setStatus('Ссылка скопирована');
              } catch {
                setStatus('Выделите ссылку в поле и скопируйте вручную.');
              }
            }}
          >
            Скопировать ссылку
          </Button>
          {typeof navigator.share === 'function' && (
            <Button
              variant="light"
              leftSection={<IconShare size={18} />}
              onClick={async () => {
                try {
                  await navigator.share({ title: 'Настройки профиля ПоСоставу', url: share.url });
                } catch (e) {
                  if (!(e instanceof DOMException && e.name === 'AbortError'))
                    setStatus('Не удалось отправить ссылку. Скопируйте её вручную.');
                }
              }}
            >
              Отправить
            </Button>
          )}
          {status && (
            <Text role="status" size="sm">
              {status}
            </Text>
          )}
        </Stack>
      )}
    </Modal>
  );
}

export function ImportDialog({
  replace,
  busy,
  apply,
}: {
  replace: boolean;
  busy: boolean;
  apply: (token: string) => Promise<void>;
}) {
  const { hash, pathname, search } = useLocation();
  const navigate = useNavigate();
  const [token, setToken] = useState('');
  const [message, setMessage] = useState('');
  const [lastHash, setLastHash] = useState('');
  // A second link can open in the same tab while the profile is already mounted.
  if (hash !== lastHash) {
    setLastHash(hash);
    if (hash.startsWith('#transfer=')) {
      setToken(hash.slice(10));
      setMessage('');
    }
  }
  useEffect(() => {
    if (!hash.startsWith('#transfer=')) return;
    void navigate(pathname + search, { replace: true });
  }, [hash, navigate, pathname, search]);
  const close = () => {
    if (!busy) {
      setToken('');
      setMessage('');
    }
  };
  return (
    <Modal
      opened={!!token}
      centered
      onClose={close}
      title="Перенести настройки?"
      closeButtonProps={{ 'aria-label': 'Закрыть' }}
    >
      <Stack>
        <Text>
          Вы получите копию пожеланий и ценовых категорий. После переноса ссылка перестанет
          действовать.
        </Text>
        {replace && (
          <Alert color="orange">
            Ваши текущие пожелания и категории будут заменены. Остаток проверок не изменится.
          </Alert>
        )}
        {message && (
          <Alert color="orange" role="alert">
            {message}
          </Alert>
        )}
        <Group grow>
          <Button variant="default" disabled={busy} onClick={close}>
            Отмена
          </Button>
          <Button
            loading={busy}
            onClick={async () => {
              setMessage('');
              try {
                await apply(token);
                setToken('');
              } catch (e) {
                setMessage(e instanceof Error ? e.message : 'Не удалось перенести настройки.');
              }
            }}
          >
            Перенести
          </Button>
        </Group>
      </Stack>
    </Modal>
  );
}
