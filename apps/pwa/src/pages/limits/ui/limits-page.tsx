import { Alert, Button, Group, Paper, Stack, Text, Title } from '@mantine/core';
import { useNetwork } from '@mantine/hooks';
import {
  IconCalendarMonth,
  IconCheck,
  IconGift,
  IconInfoCircle,
  IconScan,
} from '@tabler/icons-react';
import { Link } from 'react-router';

import { BalancePanel, useCheck } from '@/features/check';

import styles from './limits-page.module.css';

export function LimitsPage() {
  const {
    allowance: { balance, exhausted, claim, claiming, claimFailed },
    result,
  } = useCheck();
  const { online } = useNetwork();
  const active = !!balance?.demo;
  return (
    <Stack gap="lg" className={styles.page}>
      <Title order={1} className={styles.title}>
        Лимиты проверок
      </Title>
      <div className={styles.layout}>
        <Stack>
          <BalancePanel details />
          <Paper className={styles.pack}>
            <Stack gap="sm">
              <Group gap="sm" wrap="nowrap">
                <IconGift size={26} stroke={1.7} className={styles.icon} aria-hidden="true" />
                <Title order={2} className={styles.subtitle}>
                  Демопакет на 20 проверок
                </Title>
              </Group>
              <Text>
                Пакет бесплатный. Когда закончатся все проверки, его можно активировать снова. Число
                активаций не ограничено.
              </Text>
              {active && (
                <Group gap="sm" role="status">
                  <IconCheck size={19} aria-hidden="true" />
                  <Text fw={700}>Демопакет активен</Text>
                </Group>
              )}
              {claimFailed && (
                <Alert color="orange" role="alert">
                  Не удалось подтвердить активацию. Повторите попытку. Дважды пакет не начислится.
                </Alert>
              )}
              {exhausted && (
                <Button mt="sm" loading={claiming} disabled={!online || claiming} onClick={claim}>
                  {claimFailed ? 'Повторить активацию' : 'Активировать без оплаты'}
                </Button>
              )}
            </Stack>
          </Paper>
          {balance && !exhausted && (
            <Button component={Link} to="/" leftSection={<IconScan size={20} aria-hidden="true" />}>
              {result ? 'Вернуться к результату' : 'К анализу состава'}
            </Button>
          )}
        </Stack>
        <Paper className={styles.rules}>
          <Stack gap="lg">
            <div>
              <Group wrap="nowrap" gap="sm">
                <IconCalendarMonth className={styles.icon} aria-hidden="true" />
                <Title order={2} className={styles.subtitle}>
                  10 проверок каждый месяц
                </Title>
              </Group>
              <Text mt="sm">
                Первого числа в 00:00 по Москве бесплатный остаток снова станет равен 10. Проверки
                из демопакета сохранятся.
              </Text>
            </div>
            <div>
              <Title order={2} className={styles.subtitle}>
                Когда спишется проверка?
              </Title>
              <Text mt="sm">
                Только когда готов новый результат. Сначала расходуются бесплатные проверки, затем
                демопакет.
              </Text>
              <Text mt="sm">
                За ошибку, повтор запроса, открытие результата и пересчёт после изменения профиля
                ничего не спишется.
              </Text>
            </div>
            <Group align="flex-start" gap="sm" wrap="nowrap">
              <IconInfoCircle size={21} stroke={1.7} className={styles.icon} aria-hidden="true" />
              <Text size="sm" c="dimmed">
                Профиль и остаток доступны в этом браузере. Если очистить данные сайта, они станут
                недоступны.
              </Text>
            </Group>
          </Stack>
        </Paper>
      </div>
    </Stack>
  );
}
