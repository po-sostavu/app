import { useEffect, useRef, useState } from 'react';
import type { RefObject } from 'react';

import { Button, Group, Modal, Paper, Stack, Text, Title } from '@mantine/core';
import {
  IconArrowsLeftRight,
  IconExternalLink,
  IconShoppingBag,
  IconZoomQuestion,
} from '@tabler/icons-react';

import type { Alternative, Result } from '@/features/check';

import { categoryLabels } from '@/entities/profile';

import { record } from '@/shared/analytics';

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
    <Stack gap="xs" className={styles.details}>
      {item.price_category && (
        <Text fw={650} size="sm">
          {item.adjacent_category ? 'Соседняя категория' : 'Ценовая категория'} ·{' '}
          {categoryLabels[item.price_category]}
        </Text>
      )}
      <Group gap="sm" justify="space-between">
        <div>
          <Text fw={760}>{priceText(item)}</Text>
          {item.price_rub !== null && (
            <Text c="dimmed" size="sm">
              {unitPriceText(item.price_rub, item.volume_ml)}
            </Text>
          )}
        </div>
        <Text size="sm" c="dimmed">
          {item.volume_ml} мл
        </Text>
      </Group>
      <Text size="sm">
        {item.stock === 'in_stock' ? 'Был в наличии на дату проверки' : 'Наличие не подтверждено'}
      </Text>
      <Text c="dimmed" size="sm">
        {item.shop} · {date.format(new Date(item.checked_on))}
      </Text>
      {item.indexed && (
        <Text c="dimmed" size="sm">
          По копии карточки в поиске. Состав и ссылку нужно сверить в магазине.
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
      <div className={styles.difference}>
        <Text fw={720}>{item.reason}</Text>
        <Text mt="sm">{item.fact}</Text>
      </div>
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
          <Text fw={630}>{fit(item)}</Text>
          <Details item={item} />
        </Stack>
      </div>
      <div>
        <Title order={3} className={styles.name}>
          Отличия в составе
        </Title>
        <Text c="dimmed" size="sm" mt="xs">
          Сравниваем написание названий. Одно и то же вещество может быть указано по-разному.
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
      <details className={styles.composition}>
        <summary>Оба состава целиком</summary>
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
      </details>
      <StoreLink item={item} position={position} />
    </Stack>
  );
}

type Props = { result: Result; heading: RefObject<HTMLHeadingElement | null> };

export function Alternatives({ result, heading }: Props) {
  const { alternatives, incomplete } = result;
  const [selected, setSelected] = useState<number | null>(null);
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
  }, [heading, alternatives]);
  const choice = selected === null ? undefined : alternatives[selected];

  return (
    <Stack gap="md" component="section">
      <Title order={2} tabIndex={-1} ref={heading} className={styles.heading}>
        Альтернативы
      </Title>
      {incomplete && <Text>Не все варианты удалось проверить. Оценка вашего шампуня готова.</Text>}
      {!alternatives.length ? (
        <Paper className={home.card}>
          <Group gap="md" align="flex-start" wrap="nowrap">
            <IconZoomQuestion size={30} stroke={1.6} aria-hidden="true" className={styles.icon} />
            <div>
              <Text fw={720}>Нет подходящих вариантов в подборке</Text>
              <Text mt="xs" c="dimmed" size="sm">
                {incomplete
                  ? 'Для рекомендации недостаточно проверенных данных о других составах.'
                  : 'В небольшом каталоге не нашли замену с учётом предпочтений, бюджета и наличия.'}
              </Text>
            </div>
          </Group>
        </Paper>
      ) : (
        <>
          <Text c="dimmed">
            Категории сравниваем по цене за одинаковый объём. На карточке указана цена флакона.
            Перед покупкой уточните состав, цену и наличие в магазине.
          </Text>
          <div className={styles.cards}>
            {alternatives.map((item, index) => (
              <Paper key={item.id} component="article" className={styles.card}>
                <div className={styles.fit}>
                  <IconShoppingBag size={18} aria-hidden="true" />
                  {fit(item)}
                </div>
                <Title order={3} className={styles.name}>
                  {item.title}
                </Title>
                <Text>{item.reason}</Text>
                <Text size="sm" c="dimmed">
                  {item.fact}
                </Text>
                <Details item={item} />
                <div className={styles.actions}>
                  <Button
                    variant="default"
                    leftSection={<IconArrowsLeftRight size={18} aria-hidden="true" />}
                    aria-label={'Сравнить с ' + item.title}
                    onClick={() => {
                      setSelected(index);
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
        </>
      )}
      <Modal
        opened={!!choice}
        onClose={() => setSelected(null)}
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
