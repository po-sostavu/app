import { useEffect, useRef } from 'react';

import { Alert, Button, Group, Loader, Stack, Text } from '@mantine/core';

import { useCheck } from '@/features/check';

import { explanation, newAttempt } from '../model/errors';
import styles from './home-page.module.css';

export function Feedback({ online }: { online: boolean }) {
  const { busy, sending, photo, code, ticket, forget, retry } = useCheck();
  const region = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (busy || code) region.current?.scrollIntoView({ block: 'nearest' });
  }, [busy, code]);

  const reshoot =
    code === 'invalid_photo' || code === 'unreadable_label' || code === 'payload_too_large';
  if (!busy && !code) return null;
  return (
    <div ref={region} className={styles.feedback}>
      {busy ? (
        <Group role="status" wrap="nowrap">
          <Loader size="sm" />
          <div>
            <Text fw={700}>{sending ? 'Отправляем фото…' : 'Проверяем состав…'}</Text>
            <Text size="sm" c="dimmed">
              Это может занять до двух минут. Можно перейти в профиль и вернуться.
            </Text>
          </div>
        </Group>
      ) : (
        code && (
          <Alert
            color="orange"
            title={reshoot ? 'Нужен другой снимок' : 'Проверка не завершена'}
            role="alert"
          >
            <Stack gap="sm">
              <Text size="sm">{explanation(code)}</Text>
              {ticket &&
                !ticket.accepted &&
                photo &&
                !newAttempt(code) &&
                !reshoot &&
                code !== 'unknown_outcome' && (
                  <Text size="sm">
                    Сначала проверим статус. Повторно отправим фото с тем же ключом, только если
                    запрос не дошёл.
                  </Text>
                )}
              {ticket && !photo && (reshoot || code === 'limit_exhausted') && (
                <Button size="sm" onClick={forget}>
                  К новой проверке
                </Button>
              )}
              {!reshoot && code !== 'limit_exhausted' && (
                <Group gap="sm">
                  {newAttempt(code) && ticket ? (
                    <Button size="sm" onClick={forget} variant="default">
                      {photo ? 'Вернуться к фото' : 'К новой проверке'}
                    </Button>
                  ) : (
                    <Button size="sm" onClick={retry} disabled={!online}>
                      {ticket?.accepted || (ticket && !photo) || code === 'unknown_outcome'
                        ? 'Проверить статус'
                        : 'Повторить'}
                    </Button>
                  )}
                  {ticket && !photo && !newAttempt(code) && (
                    <Button size="sm" variant="subtle" onClick={forget}>
                      К новой проверке
                    </Button>
                  )}
                </Group>
              )}
            </Stack>
          </Alert>
        )
      )}
    </div>
  );
}
