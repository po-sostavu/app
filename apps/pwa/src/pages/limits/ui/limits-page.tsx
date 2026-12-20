import { ActionIcon, Button, Group, Stack, Text, Title } from '@mantine/core';
import { useNetwork } from '@mantine/hooks';
import { IconChevronDown, IconRefresh, IconScan } from '@tabler/icons-react';
import { Link } from 'react-router';

import { BalancePanel, useCheck } from '@/features/check';

import styles from './limits-page.module.css';
import { PackPicker } from './pack-picker';

export function LimitsPage() {
  const { online } = useNetwork();
  const {
    allowance: { balance, exhausted, refresh, refreshing },
    photo,
    result,
  } = useCheck();
  return (
    <Stack gap="md">
      <Group justify="space-between" gap="xs" wrap="nowrap">
        <Title order={1} className={styles.title}>
          Лимиты проверок
        </Title>
        {online && balance && (
          <ActionIcon
            size={44}
            variant="subtle"
            loading={refreshing}
            onClick={refresh}
            aria-label="Обновить"
            title="Обновить остаток"
          >
            <IconRefresh size={21} aria-hidden="true" />
          </ActionIcon>
        )}
      </Group>
      <BalancePanel />
      <PackPicker />
      {balance && !exhausted && (photo || result) && (
        <Button component={Link} to="/" leftSection={<IconScan size={20} aria-hidden="true" />}>
          {result ? 'Вернуться к результату' : 'К анализу состава'}
        </Button>
      )}
      <details className={styles.rules}>
        <summary>
          Как списываются проверки
          <IconChevronDown size={18} aria-hidden="true" />
        </summary>
        <Stack gap="sm" mt="xs">
          <Text>
            За новый результат списываем одну проверку. Сначала расходуются бесплатные, затем
            оплаченные.
          </Text>
          <Text>
            Первого числа каждого месяца в 00:00 по Москве снова доступно 10 бесплатных проверок.
            Оплаченные сохраняются.
          </Text>
          <Text>
            За ошибку, повтор запроса, открытие результата и пересчёт после изменения профиля ничего
            не спишется.
          </Text>
          <Text size="sm" c="dimmed">
            Профиль и остаток доступны в этом браузере. Если очистить данные сайта, они станут
            недоступны.
          </Text>
        </Stack>
      </details>
    </Stack>
  );
}
