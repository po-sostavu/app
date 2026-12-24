import { useEffect, useRef, useState } from 'react';

import { ActionIcon, Button, Group, Loader, Stack, Text, Title } from '@mantine/core';
import { useNetwork, useReducedMotion } from '@mantine/hooks';
import { IconRefresh, IconScan } from '@tabler/icons-react';
import { Link } from 'react-router';

import { BalancePanel, useCheck } from '@/features/check';

import { record } from '@/shared/analytics';
import { Disclosure } from '@/shared/ui';

import styles from './limits-page.module.css';
import { PackPicker } from './pack-picker';

function RefreshBalance() {
  const {
    allowance: { refresh, refreshing },
  } = useCheck();
  const reducedMotion = useReducedMotion();
  const [spinning, setSpinning] = useState(false);
  const rotating = spinning && !reducedMotion;
  return (
    <ActionIcon
      size={44}
      variant="subtle"
      aria-busy={refreshing}
      aria-disabled={refreshing || rotating}
      onClick={() => {
        if (refreshing || rotating) return;
        setSpinning(!reducedMotion);
        refresh();
      }}
      aria-label="Обновить остаток"
      title="Обновить остаток"
    >
      <IconRefresh
        className={rotating ? styles.spinning : undefined}
        onAnimationIteration={() => {
          if (!refreshing) setSpinning(false);
        }}
        size={21}
        aria-hidden="true"
      />
    </ActionIcon>
  );
}

export function LimitsPage() {
  const { online } = useNetwork();
  const {
    needsLogin,
    allowance: { balance, exhausted },
    photo,
    result,
  } = useCheck();
  const viewed = useRef(false);
  useEffect(() => {
    if (balance && !needsLogin && !viewed.current) {
      viewed.current = true;
      record({ kind: 'limits_opened' });
    }
  }, [balance, needsLogin]);
  if (needsLogin) return <Loader aria-label="Обновляем лимиты" m="auto" />;
  return (
    <Stack className={styles.limits} gap="sm">
      <Group justify="space-between" gap="xs" wrap="nowrap">
        <Title order={1} className={styles.title}>
          Лимиты проверок
        </Title>
        {online && balance && <RefreshBalance />}
      </Group>
      <BalancePanel />
      <PackPicker />
      {balance && !exhausted && (photo || result) && (
        <Button component={Link} to="/" leftSection={<IconScan size={20} aria-hidden="true" />}>
          {result ? 'Вернуться к результату' : 'К анализу состава'}
        </Button>
      )}
      <Disclosure label="Как списываются проверки">
        <Stack gap="sm">
          <Text>
            За каждый новый результат списываем одну проверку. Сначала расходуются бесплатные, затем
            купленные.
          </Text>
          <Text>
            Первого числа каждого месяца в 00:00 по Москве вы получаете 10 бесплатных проверок.
            Купленные проверки переносятся на следующий месяц.
          </Text>
          <Text>
            Если проверка не удалась, остаток не изменится. Повторный просмотр и пересчёт после
            изменения профиля бесплатны.
          </Text>
        </Stack>
      </Disclosure>
    </Stack>
  );
}
