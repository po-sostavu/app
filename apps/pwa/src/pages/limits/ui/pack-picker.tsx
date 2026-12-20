import { useState } from 'react';

import { Alert, Button, Group, Loader, Modal, Paper, Stack, Text, Title } from '@mantine/core';
import { useNetwork } from '@mantine/hooks';
import { IconCheck, IconChevronRight, IconShoppingBag } from '@tabler/icons-react';

import { sameOffer, useCheck } from '@/features/check';
import type { Offer } from '@/features/check';

import styles from './pack-picker.module.css';

const rubles = new Intl.NumberFormat('ru-RU');
const perCheck = new Intl.NumberFormat('ru-RU', {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

function price(offer: Offer) {
  return rubles.format(offer.price_rub) + ' ₽';
}

function unit(offer: Offer) {
  return perCheck.format(offer.price_rub / offer.checks) + ' ₽ за проверку';
}

export function PackPicker() {
  const {
    allowance: { balance },
  } = useCheck();
  if (!balance) return null;
  if (balance.paid > 0)
    return (
      <Paper className={styles.active} role="status">
        <Group gap="sm" wrap="nowrap">
          <IconCheck size={24} aria-hidden="true" />
          <Title order={2} className={styles.title}>
            Пакет подключён
          </Title>
        </Group>
        <Text mt="xs" size="sm">
          Пробная оплата прошла без списания денег. Оплаченные проверки доступны в этом браузере.
        </Text>
      </Paper>
    );
  return <Offers offers={balance.offers} />;
}

function Offers({ offers }: { offers: Offer[] }) {
  const {
    allowance: { exhausted, claim, claiming, pendingOffer, selectionChanged },
  } = useCheck();
  const { online } = useNetwork();
  const [chosen, setChosen] = useState<Offer | null>(null);
  const close = () => setChosen(null);
  const current = chosen && offers.find((offer) => sameOffer(offer, chosen));
  return (
    <Paper className={styles.picker}>
      <Stack gap="sm">
        <Group gap="sm" wrap="nowrap">
          <IconShoppingBag className={styles.icon} size={24} stroke={1.7} aria-hidden="true" />
          <Title order={2} className={styles.title}>
            Пакеты проверок
          </Title>
        </Group>
        {claiming ? (
          <Group role="status" gap="sm" wrap="nowrap">
            <Loader size="sm" />
            <Text>Проверяем зачисление…</Text>
          </Group>
        ) : pendingOffer ? (
          <>
            <Alert color="orange" title="Покупка пока не подтверждена">
              {pendingOffer.checks} проверок за {price(pendingOffer)}. Сначала сверим остаток.
              Дважды пакет не начислится.
            </Alert>
            <Button disabled={!online} onClick={() => claim(pendingOffer)}>
              Повторить зачисление
            </Button>
          </>
        ) : !offers.length ? (
          <Text c="dimmed" size="sm">
            Пакеты пока недоступны. Обновите остаток позже.
          </Text>
        ) : (
          <>
            {selectionChanged && (
              <Alert color="orange">
                Условия изменились. Проверьте стоимость и выберите пакет заново.
              </Alert>
            )}
            <Text size="sm" c="dimmed">
              {exhausted
                ? 'Разовая покупка без подписки. Выберите, сколько проверок вам нужно.'
                : 'Купить можно, когда закончатся проверки.'}
            </Text>
            <Stack gap="xs">
              {offers.map((offer) => (
                <button
                  key={offer.id}
                  type="button"
                  className={styles.offer}
                  aria-haspopup="dialog"
                  onClick={() => setChosen(offer)}
                >
                  <span className={styles.description}>
                    <strong>{offer.checks} проверок</strong>
                    <span>{unit(offer)}</span>
                  </span>
                  <strong className={styles.price}>{price(offer)}</strong>
                  <IconChevronRight size={18} aria-hidden="true" className={styles.icon} />
                </button>
              ))}
            </Stack>
          </>
        )}
      </Stack>
      <Modal
        opened={!!chosen}
        onClose={close}
        centered
        size="sm"
        radius="lg"
        title={exhausted ? 'Покупка пакета' : 'Условия пакета'}
        closeButtonProps={{ 'aria-label': 'Закрыть' }}
      >
        {chosen && (
          <Stack gap="md">
            <div className={styles.summary}>
              <Group justify="space-between" gap="xs">
                <Text fw={700}>{chosen.checks} проверок</Text>
                <Text fw={750} size="lg">
                  {price(chosen)}
                </Text>
              </Group>
              <Text size="sm" c="dimmed" mt={4}>
                {unit(chosen)}
              </Text>
            </div>
            <Text>
              Без подписки и автопродления. Неиспользованные проверки перейдут на следующий месяц.
            </Text>
            {!current ? (
              <Alert color="orange">
                Цена или размер пакета изменились. Выберите пакет заново.
              </Alert>
            ) : !exhausted ? (
              <Text size="sm" c="dimmed">
                Покупка станет доступна, когда закончатся проверки.
              </Text>
            ) : (
              <>
                <Text fw={630}>Пробная оплата. Деньги не спишутся.</Text>
                {!online && <Text size="sm">Для покупки нужен интернет.</Text>}
                <Button
                  disabled={!online || claiming}
                  onClick={() => {
                    close();
                    claim(current);
                  }}
                >
                  Оплатить {price(current)}
                </Button>
              </>
            )}
            <Button variant="default" data-autofocus onClick={close}>
              {exhausted ? 'Отмена' : 'Понятно'}
            </Button>
          </Stack>
        )}
      </Modal>
    </Paper>
  );
}
