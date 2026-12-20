import { useEffect, useRef, useState } from 'react';

import { Button, Paper, Stack, Text, Title } from '@mantine/core';
import {
  IconArrowDown,
  IconChevronDown,
  IconCircleCheck,
  IconCircleMinus,
  IconHelpCircle,
  IconInfoCircle,
  IconListDetails,
  IconScan,
  IconZoomExclamation,
} from '@tabler/icons-react';

import type { LabelFrame, Result } from '@/features/check';
import { BalancePanel } from '@/features/check';

import { Alternatives } from './alternatives';
import styles from './answer.module.css';
import home from './home-page.module.css';
import { PhotoViewer } from './photo-viewer';
import { ProfileLink } from './profile-link';

const verdictIcons = {
  suitable: IconCircleCheck,
  unsuitable: IconCircleMinus,
  unclear: IconHelpCircle,
};

function Reasons({ items }: { items: Result['reasons'] | Result['common_reasons'] }) {
  return (
    <Stack gap="md">
      {items.map(({ reason, fact, ...item }, i) => (
        <div className={styles.evidence} key={i}>
          <Text fw={560}>{reason}</Text>
          <Text size="sm" mt="xs" c="dimmed">
            {'basis' in item && item.basis === 'not_listed' ? 'В списке не указано' : 'На этикетке'}{' '}
            — <strong>{fact}</strong>
          </Text>
        </div>
      ))}
    </Stack>
  );
}

function Ingredients({ result }: { result: Result }) {
  const [expanded, setExpanded] = useState(false);
  const items = expanded ? result.ingredients : result.ingredients.slice(0, 4);
  return (
    <Paper component="section" className={home.card}>
      <Stack gap="md">
        <Title order={2} className={home.subtitle}>
          Ингредиенты и их назначение
        </Title>
        <Text>{result.summary}</Text>
        <Reasons items={result.common_reasons} />
        <dl id="ingredients" className={styles.list}>
          {items.map(({ name, role }, index) => (
            <div key={index}>
              <dt>
                <span aria-hidden="true">{index + 1}</span>
                {name}
              </dt>
              <dd>{role}</dd>
            </div>
          ))}
        </dl>
        {result.ingredients.length > 4 && (
          <Button
            variant="light"
            onClick={() => setExpanded(!expanded)}
            aria-expanded={expanded}
            aria-controls="ingredients"
            rightSection={<IconChevronDown size={18} aria-hidden="true" className={styles.arrow} />}
          >
            {expanded ? 'Свернуть список' : 'Все ингредиенты · ' + result.ingredients.length}
          </Button>
        )}
        <details className={styles.raw}>
          <summary>
            <IconListDetails size={20} aria-hidden="true" />
            Текст с этикетки
            <IconChevronDown size={18} aria-hidden="true" className={styles.arrow} />
          </summary>
          <Text size="sm" mt="sm">
            {result.label}
          </Text>
        </details>
      </Stack>
    </Paper>
  );
}

export function Answer({
  result,
  original,
  reset,
}: {
  result: Result;
  original: LabelFrame | null;
  reset: () => void;
}) {
  const heading = useRef<HTMLHeadingElement>(null);
  const choices = useRef<HTMLHeadingElement>(null);
  const Status = verdictIcons[result.verdict];
  const missingReason = result.reasons.length === 0;
  const limits =
    missingReason && result.limitations.length > 1
      ? result.limitations.slice(1)
      : result.limitations;
  useEffect(() => {
    window.scrollTo(0, 0);
    heading.current?.focus({ preventScroll: true });
  }, []);
  return (
    <div className={styles.grid}>
      <Stack gap="md" className={styles.analysis}>
        <Paper
          component="section"
          className={styles.verdict}
          data-verdict={result.verdict}
          withBorder={false}
        >
          <div className={styles.conclusion}>
            <Status size={34} stroke={1.8} aria-hidden="true" />
            <Title ref={heading} order={1} tabIndex={-1} className={home.title}>
              {result.conclusion}
            </Title>
          </div>
          <Stack gap="md" mt="md">
            {missingReason ? (
              <Text>{result.limitations[0]}</Text>
            ) : (
              <Reasons items={result.reasons} />
            )}
            {original && <PhotoViewer original frame={original} />}
            {result.alternatives.length > 0 && (
              <Button
                variant="default"
                size="sm"
                className={styles.jump}
                onClick={() => {
                  choices.current?.focus({ preventScroll: true });
                  choices.current?.scrollIntoView({ block: 'start' });
                }}
                rightSection={<IconArrowDown size={18} aria-hidden="true" />}
              >
                К альтернативам · {result.alternatives.length}
              </Button>
            )}
          </Stack>
        </Paper>
        <Ingredients result={result} />
        <Paper component="section" className={home.card}>
          <Stack gap="md">
            <Title order={2} className={styles.sectionTitle}>
              <IconZoomExclamation aria-hidden="true" size={25} />
              Возможные нежелательные компоненты
            </Title>
            {result.cautions.length > 0 ? (
              <Reasons items={result.cautions} />
            ) : (
              <Text>
                В разборе нет отдельных замечаний. Индивидуальная реакция всё равно возможна.
              </Text>
            )}
            <div className={styles.limits}>
              <Title order={2} className={styles.sectionTitle}>
                <IconInfoCircle aria-hidden="true" size={25} />
                Ограничения оценки
              </Title>
              {limits.map((line) => (
                <Text mt="sm" key={line}>
                  {line}
                </Text>
              ))}
              <Text c="dimmed" size="sm" mt="sm">
                При чтении этикетки возможны ошибки. Если вам важно исключить компонент, сверьтесь с
                упаковкой.
              </Text>
            </div>
          </Stack>
        </Paper>
      </Stack>
      <div className={styles.choices}>
        <Alternatives result={result} heading={choices} />
      </div>
      <div className={styles.controls}>
        <Stack gap="md">
          <Button
            onClick={() => {
              reset();
              window.scrollTo(0, 0);
              document.getElementById('main-content')?.focus({ preventScroll: true });
            }}
            leftSection={<IconScan size={20} aria-hidden="true" />}
          >
            Проверить другой шампунь
          </Button>
          <ProfileLink />
          <BalancePanel />
          <Text size="sm" c="dimmed">
            Результат можно открыть в этой вкладке в течение 24 часов или до следующей проверки.
            Измените профиль, чтобы бесплатно обновить оценку.
          </Text>
        </Stack>
      </div>
    </div>
  );
}
