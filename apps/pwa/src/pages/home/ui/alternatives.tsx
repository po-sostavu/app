import { useEffect, useRef, useState } from 'react';

import { Button, Group, Modal, Paper, Stack, Text, Title } from '@mantine/core';
import { IconArrowsLeftRight, IconExternalLink, IconZoomQuestion } from '@tabler/icons-react';

import type { Alternative, Result } from '@/features/check';

import { categoryLabels } from '@/entities/profile';

import { record } from '@/shared/analytics';
import { Disclosure } from '@/shared/ui';

import { compareNames, priceText, unitPriceText } from '../model/comparison';
import styles from './alternatives.module.css';
import home from './home-page.module.css';

const date = new Intl.DateTimeFormat('ru-RU', {
  timeZone: 'UTC',
  day: 'numeric',
  month: 'long',
  year: 'numeric',
});

function StoreLink({ item, position }: { item: Alternative; position: number }) {
  return (
    <Button
      component="a"
      href={item.url}
      target="_blank"
      rel="noopener noreferrer"
      onClick={() => record({ kind: 'store_opened', position })}
      aria-label={'В магазин — ' + item.shop + ', ' + item.title + ' (в новой вкладке)'}
      rightSection={<IconExternalLink size={18} aria-hidden="true" />}
    >
      В магазин
    </Button>
  );
}

function Details({ item }: { item: Alternative }) {
  return (
    <Stack gap={4} className={styles.details}>
      <Group gap={6}>
        <Text fw={760}>{priceText(item)}</Text>
        <Text c="dimmed" size="sm">
          за {item.volume_ml} мл
        </Text>
        {item.price_rub !== null && (
          <Text c="dimmed" size="sm">
            · {unitPriceText(item.price_rub, item.volume_ml)}
          </Text>
        )}
      </Group>
      {item.price_category && (
        <Text size="sm" fw={650}>
          {item.adjacent_category ? 'Соседняя категория · ' : 'Категория · '}
          {categoryLabels[item.price_category]}
        </Text>
      )}
      <Text size="sm" c="dimmed">
        {item.shop} · {date.format(new Date(item.checked_on))} ·{' '}
        {item.stock === 'in_stock' ? 'Был в наличии' : 'Наличие не подтверждено'}
      </Text>
      {item.indexed && (
        <Text c="dimmed" size="sm">
          Данные из поиска. Сверьте состав и ссылку в магазине.
        </Text>
      )}
    </Stack>
  );
}

function fit(item: Alternative) {
  return item.fit === 'strong' ? 'Соответствует запросу' : 'Частичное совпадение';
}

function Comparison({
  result,
  item,
  position,
}: {
  result: Result;
  item: Alternative;
  position: number;
}) {
  const names = result.ingredients.map((i) => i.name);
  const diff = compareNames(names, item.components);
  return (
    <Stack gap="md" className={styles.comparison}>
      <div className={styles.pair}>
        <Stack gap="sm">
          <Title order={3} className={styles.name}>
            Ваш шампунь
          </Title>
          <Text fw={630}>{result.conclusion}</Text>
          {result.reasons.length ? (
            result.reasons.map((r) => (
              <Text size="sm" key={r.reason}>
                {r.reason}{' '}
                <strong>
                  {r.basis === 'listed' ? 'Указано' : 'Нет в списке'} — {r.fact}
                </strong>
              </Text>
            ))
          ) : (
            <Text size="sm">{result.limitations[0]}</Text>
          )}
        </Stack>
        <Stack gap="sm">
          <Title order={3} className={styles.name}>
            {item.title}
          </Title>
          <Text className={styles.fit}>{fit(item)}</Text>
          <Text fw={630}>{item.reason}</Text>
          <Text size="sm">{item.fact}</Text>
          <Details item={item} />
        </Stack>
      </div>
      <div>
        <Title order={3} className={styles.name}>
          Отличия в составе
        </Title>
        <Text c="dimmed" size="sm" mt="xs">
          Сравниваем названия. Одно вещество может быть записано по-разному.
        </Text>
      </div>
      <div className={styles.pair}>
        <div>
          <Text fw={730}>Только на фото · {diff.original.length}</Text>
          <Text mt="xs" size="sm">
            {diff.original.join(', ') || 'Нет отличий'}
          </Text>
        </div>
        <div>
          <Text fw={730}>Только в альтернативе · {diff.alternative.length}</Text>
          <Text mt="xs" size="sm">
            {diff.alternative.join(', ') || 'Нет отличий'}
          </Text>
        </div>
      </div>
      <div>
        <Text fw={730}>В обоих списках · {diff.shared.length}</Text>
        <Text mt="xs" size="sm">
          {diff.shared.join(', ') || 'Нет совпадений по написанию'}
        </Text>
      </div>
      <Disclosure label="Оба состава целиком">
        <div className={styles.pair}>
          <div>
            <Text fw={700}>С фото</Text>
            <Text size="sm" mt="xs">
              {result.label}
            </Text>
          </div>
          <div>
            <Text fw={700}>Из каталога</Text>
            <Text size="sm" mt="xs">
              {item.components.join(', ')}
            </Text>
          </div>
        </div>
      </Disclosure>
      <StoreLink item={item} position={position} />
    </Stack>
  );
}

export function Alternatives({ result }: { result: Result }) {
  const heading = useRef<HTMLHeadingElement>(null);
  const { alternatives, incomplete } = result;
  const [selected, setSelected] = useState<number | null>(null);
  const [opened, setOpened] = useState(false);
  const seen = useRef(false);
  useEffect(() => {
    const target = heading.current;
    if (!target || seen.current || !('IntersectionObserver' in window)) return;
    const observer = new IntersectionObserver(([entry]) => {
      if (!entry?.isIntersecting || seen.current) return;
      seen.current = true;
      observer.disconnect();
      record({ kind: 'alternatives_viewed', count: alternatives.length });
    });
    observer.observe(target);
    return () => observer.disconnect();
  }, [alternatives]);
  const choice = selected === null ? undefined : alternatives[selected];

  return (
    <Stack gap="md" component="section">
      <Title order={2} ref={heading} className={styles.heading}>
        Альтернативы
      </Title>
      {incomplete && <Text>Не все варианты удалось проверить.</Text>}
      {!alternatives.length ? (
        <Paper className={home.card}>
          <Group gap="md" align="flex-start" wrap="nowrap">
            <IconZoomQuestion size={30} stroke={1.6} aria-hidden="true" className={styles.icon} />
            <div>
              <Text fw={720}>Нет подходящих вариантов в подборке</Text>
              <Text mt="xs" c="dimmed" size="sm">
                {incomplete
                  ? 'Недостаточно данных о других составах.'
                  : 'В каталоге нет замены с учётом пожеланий, бюджета и наличия.'}
              </Text>
            </div>
          </Group>
        </Paper>
      ) : (
        <>
          <div className={styles.cards}>
            {alternatives.map((item, index) => (
              <Paper key={item.id} component="article" className={styles.card}>
                <div className={styles.fit}>{fit(item)}</div>
                <Title order={3} className={styles.name}>
                  {item.title}
                </Title>
                <Text>{item.fact}</Text>
                <Details item={item} />
                <div className={styles.actions}>
                  <Button
                    variant="default"
                    leftSection={<IconArrowsLeftRight size={18} aria-hidden="true" />}
                    aria-label={'Сравнить с ' + item.title}
                    onClick={() => {
                      setSelected(index);
                      setOpened(true);
                      record({ kind: 'compared', position: index + 1 });
                    }}
                  >
                    Сравнить
                  </Button>
                  <StoreLink item={item} position={index + 1} />
                </div>
              </Paper>
            ))}
          </div>
          <Text size="sm" c="dimmed">
            Перед покупкой уточните состав, цену и наличие в магазине.
          </Text>
        </>
      )}
      <Modal
        opened={opened && !!choice}
        onClose={() => setOpened(false)}
        onExitTransitionEnd={() => setSelected(null)}
        title="Сравнение шампуней"
        size={680}
        closeButtonProps={{ 'aria-label': 'Закрыть сравнение' }}
        xOffset={10}
        yOffset={16}
        radius="lg"
      >
        {choice && selected !== null && (
          <Comparison result={result} item={choice} position={selected + 1} />
        )}
      </Modal>
    </Stack>
  );
}
