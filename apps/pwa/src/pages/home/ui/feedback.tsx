import { useEffect, useRef } from 'react';

import { Alert, Button, Group, Loader, Stack, Text, Title } from '@mantine/core';

import { explanation, newAttempt, useCheck } from '@/features/check';

import styles from './home-page.module.css';

export function Feedback({ online }: { online: boolean }) {
  const {
    busy,
    sending,
    photo,
    choose,
    code,
    ticket,
    forget,
    retry,
    recalculating,
    canReassess,
    reassess,
    outdated,
  } = useCheck();
  const region = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (busy || code) region.current?.scrollIntoView({ block: 'nearest' });
  }, [busy, code]);

  const reshoot =
    code === 'invalid_photo' || code === 'unreadable_label' || code === 'payload_too_large';
  if (busy)
    return (
      <Stack ref={region} className={styles.flow} role="status" ta="center" align="center">
        <Loader size="lg" aria-hidden="true" />
        <Title order={1} className={styles.title}>
          {recalculating ? 'Обновляем оценку…' : sending ? 'Отправляем фото…' : 'Проверяем состав…'}
        </Title>
        <Text c="dimmed" maw={330} size="sm">
          {recalculating
            ? 'Используем готовый разбор. Проверку не спишем.'
            : 'Это займёт до двух минут. Можно перейти в другую вкладку и вернуться.'}
        </Text>
      </Stack>
    );
  if (!code) return null;
  const newAssessment =
    canReassess &&
    recalculating &&
    [
      'analysis_invalid',
      'capacity_full',
      'provider_unavailable',
      'processing_failed',
      'changed',
    ].includes(code);
  return (
    <div ref={region} className={styles.feedback}>
      <Alert
        color="orange"
        title={
          code === 'unreadable_label'
            ? 'Не удалось прочитать весь состав'
            : reshoot
              ? 'Нужен другой снимок'
              : 'Проверка не завершена'
        }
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
                Сначала проверим статус. Отправим фото ещё раз, только если оно не дошло.
              </Text>
            )}
          {ticket && !photo && reshoot && (
            <Button size="sm" onClick={forget}>
              К новой проверке
            </Button>
          )}
          {newAssessment && (
            <>
              <Text size="sm">
                При повторе передадим внешнему сервису составы и ваши пожелания.
              </Text>
              <Button size="sm" onClick={() => reassess()} disabled={!online}>
                Пересчитать ещё раз
              </Button>
            </>
          )}
          {!reshoot && (
            <Group gap="sm">
              {newAttempt(code) && ticket ? (
                <Button size="sm" onClick={() => choose(photo)} variant="default">
                  {photo ? 'Вернуться к фото' : 'К новой проверке'}
                </Button>
              ) : (
                <Button size="sm" onClick={retry} disabled={!online}>
                  {ticket?.accepted ||
                  outdated ||
                  (ticket && !photo && !recalculating) ||
                  code === 'unknown_outcome'
                    ? 'Проверить статус'
                    : 'Повторить'}
                </Button>
              )}
              {ticket && (!photo || outdated) && !newAttempt(code) && (
                <Button size="sm" variant="subtle" onClick={forget}>
                  К новой проверке
                </Button>
              )}
            </Group>
          )}
        </Stack>
      </Alert>
    </div>
  );
}
