import { Button, Group, Notification, Paper, Skeleton, Stack, Text } from '@mantine/core';
import { useNetwork } from '@mantine/hooks';

import type { Problem } from '../api/client';
import { useCheck } from '../model/context';
import styles from './balance-panel.module.css';

function explain(error: Problem) {
  switch (error) {
    case 'cookie':
    case 'session_required':
      return 'Войдите снова, чтобы увидеть остаток проверок.';
    case 'unsupported':
      return 'Остаток временно недоступен. Попробуйте позже.';
    case 'timeout':
      return 'Не удалось обновить остаток. Попробуйте ещё раз.';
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

export function BalancePanel() {
  const {
    allowance: { balance, exhausted, error, refresh, refreshing },
  } = useCheck();
  const { online } = useNetwork();
  return (
    <Paper className={styles.panel} component="section" aria-label="Осталось проверок">
      <Stack gap="var(--app-control-gap)" aria-live="polite">
        {balance ? (
          <>
            <Counter count={balance.free} max={10} label="Бесплатные" />
            <Counter count={balance.paid} label="Купленные" />
            <Text c="dimmed" size="sm">
              {!online
                ? 'Остаток на момент отключения от сети.'
                : (exhausted ? 'Проверки закончились. ' : '') +
                  'Бесплатные обновятся ' +
                  reset.format(new Date(balance.reset_at)) +
                  '.'}
            </Text>
          </>
        ) : !online ? (
          <Text size="sm" c="dimmed">
            Остаток появится при подключении к сети.
          </Text>
        ) : error ? (
          <>
            <Notification color="red" withCloseButton={false}>
              {explain(error)}
            </Notification>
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
    </Paper>
  );
}
