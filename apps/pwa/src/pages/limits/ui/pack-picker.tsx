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
  return <Offers offers={balance.offers} />;
}

function Offers({ offers }: { offers: Offer[] }) {
  const {
    allowance: { claim, claiming, pendingOffer, rejection, credited },
  } = useCheck();
  const { online } = useNetwork();
  const [chosen, setChosen] = useState<Offer | null>(null);
  const close = () => setChosen(null);
  const rejectionText =
    rejection === 'balance_full'
      ? 'Весь пакет не поместится на счёте. Выберите меньший или используйте часть проверок.'
      : rejection === 'balance_remaining' || rejection === 'unsupported'
        ? 'Сейчас покупка недоступна. Обновите страницу и попробуйте позже.'
        : 'Условия изменились. Проверьте стоимость и выберите пакет заново.';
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
        {pendingOffer ? (
          <>
            <Alert color="orange" title="Покупка пока не подтверждена">
              {pendingOffer.checks} проверок за {price(pendingOffer)}. Повтор не добавит пакет
              дважды.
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
            {rejection && <Alert color="orange">{rejectionText}</Alert>}
            <Group gap="xs" role="status" wrap="nowrap" className={styles.feedback}>
              {claiming ? (
                <>
                  <Loader size={16} />
                  <Text size="sm">Проверяем зачисление…</Text>
                </>
              ) : credited ? (
                <>
                  <IconCheck size={18} aria-hidden="true" />
                  <Text size="sm" fw={650}>
                    Зачислено {credited} проверок
                  </Text>
                </>
              ) : (
                <Text size="sm" c="dimmed">
                  Купленные проверки не сгорают в конце месяца
                </Text>
              )}
            </Group>
            <Stack gap="xs">
              {offers.map((offer) => (
                <button
                  key={offer.id}
                  type="button"
                  className={styles.offer}
                  aria-haspopup="dialog"
                  disabled={claiming}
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
        title="Покупка пакета"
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
              Сначала спишутся бесплатные проверки. Купленные сохранятся на следующий месяц.
            </Text>
            {!current ? (
              <Alert color="orange">
                Цена или размер пакета изменились. Выберите пакет заново.
              </Alert>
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
              Отмена
            </Button>
          </Stack>
        )}
      </Modal>
    </Paper>
  );
}
