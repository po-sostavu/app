import { Anchor, Button, Group, Paper, Skeleton, Stack, Text, Title } from '@mantine/core';
import { useNetwork } from '@mantine/hooks';
import { IconChevronRight, IconRefresh } from '@tabler/icons-react';
import { Link } from 'react-router';

import { record } from '@/shared/analytics';

import type { Problem } from '../api/client';
import { useCheck } from '../model/context';
import styles from './balance-panel.module.css';

function explain(error: Problem) {
  switch (error) {
    case 'cookie':
    case 'session_required':
      return 'Чтобы видеть остаток, разрешите браузеру сохранять данные сайта.';
    case 'unsupported':
      return 'Сервис пока не поддерживает учёт проверок.';
    case 'timeout':
      return 'Ответ не пришёл вовремя. Обновите остаток.';
    default:
      return 'Не удалось загрузить остаток. Попробуйте ещё раз.';
  }
}

function Counter({ label, count, max }: { label: string; count: number; max?: number }) {
  return (
    <div className={styles.counter}>
      <Group justify="space-between" gap="xs">
        <Text size="sm" fw={600}>
          {label}
        </Text>
        <Text size="sm" c="dimmed">
          <strong className={styles.number}>{count}</strong>
          {max ? ' из ' + max : ''}
        </Text>
      </Group>
      {max && (
        <div aria-hidden="true" className={styles.track}>
          <div style={{ width: `${(count / max) * 100}%` }} />
        </div>
      )}
    </div>
  );
}

const reset = new Intl.DateTimeFormat('ru-RU', {
  timeZone: 'Europe/Moscow',
  day: 'numeric',
  month: 'long',
});

export function BalancePanel({ details = false }: { details?: boolean }) {
  const {
    allowance: { balance, exhausted, error, refresh, refreshing },
  } = useCheck();
  const { online } = useNetwork();
  return (
    <Paper className={styles.panel}>
      <Stack gap="md">
        <Group justify="space-between" gap="sm">
          <Title order={2} className={styles.heading}>
            Осталось проверок
          </Title>
          {details && online && balance && (
            <Button
              variant="subtle"
              size="compact-sm"
              mih={44}
              px="sm"
              onClick={refresh}
              loading={refreshing}
              aria-label="Обновить"
              miw={44}
            >
              <IconRefresh size={18} aria-hidden="true" />
              <Text component="span" fw={650} size="sm" ml={6} visibleFrom="xs">
                Обновить
              </Text>
            </Button>
          )}
        </Group>
        <Stack gap="md" aria-live="polite">
          {balance ? (
            <>
              <Counter count={balance.free} max={10} label="Бесплатные" />
              <Counter count={balance.paid} label="Оплаченные" />
              <Text c="dimmed" size="sm">
                {!online
                  ? 'Остаток на момент отключения. Сверим его при подключении.'
                  : exhausted
                    ? 'Проверки закончились. Выберите пакет или дождитесь обновления бесплатных проверок.'
                    : 'Обновление бесплатных проверок — ' +
                      reset.format(new Date(balance.reset_at)) +
                      ' в 00:00 по Москве.'}
              </Text>
            </>
          ) : !online ? (
            <Text size="sm" c="dimmed">
              Остаток появится при подключении к сети.
            </Text>
          ) : error ? (
            <>
              <Text size="sm">{explain(error)}</Text>
              <Button variant="default" loading={refreshing} onClick={refresh}>
                Обновить остаток
              </Button>
            </>
          ) : (
            <>
              <Skeleton height={12} />
              <Skeleton height={12} />
              <Text size="sm" c="dimmed">
                Получаем остаток…
              </Text>
            </>
          )}
        </Stack>
      </Stack>
      {!details && (
        <Anchor
          component={Link}
          to="/limits"
          className={styles.link}
          onClick={() => record({ kind: 'limits_opened' })}
          underline="never"
        >
          {exhausted ? 'Выбрать пакет' : 'Как работают лимиты'}{' '}
          <IconChevronRight size={19} aria-hidden="true" />
        </Anchor>
      )}
    </Paper>
  );
}
