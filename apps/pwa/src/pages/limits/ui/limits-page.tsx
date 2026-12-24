import { ActionIcon, Button, Group, Stack, Text, Title } from '@mantine/core';
import { useNetwork } from '@mantine/hooks';
import { IconRefresh, IconScan } from '@tabler/icons-react';
import { Link } from 'react-router';

import { BalancePanel, useCheck } from '@/features/check';

import { Disclosure } from '@/shared/ui';

import styles from './limits-page.module.css';
import { PackPicker } from './pack-picker';

export function LimitsPage() {
  const { online } = useNetwork();
  const {
    needsLogin,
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
        {!needsLogin && online && balance && (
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
      {needsLogin ? (
        <Stack gap="sm">
          <Text>Войдите в профиль, чтобы проверять составы, видеть остаток и выбирать пакеты.</Text>
          <Button component={Link} to="/profile" state={{ from: 'limits' }} disabled={!online}>
            Войти в профиль
          </Button>
        </Stack>
      ) : (
        <>
          <BalancePanel />
          <PackPicker />
        </>
      )}
      {!needsLogin && balance && !exhausted && (photo || result) && (
        <Button component={Link} to="/" leftSection={<IconScan size={20} aria-hidden="true" />}>
          {result ? 'Вернуться к результату' : 'К анализу состава'}
        </Button>
      )}
      <Disclosure label="Как списываются проверки">
        <Stack gap="sm">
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
            Если очистить данные сайта, браузер потеряет доступ к профилю и остатку проверок. По
            ссылке можно перенести только настройки профиля.
          </Text>
        </Stack>
      </Disclosure>
    </Stack>
  );
}
