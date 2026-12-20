import { useEffect, useRef } from 'react';

import { Accordion, Button, Paper, Stack, Text, Title } from '@mantine/core';
import {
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

import { Alternatives } from './alternatives';
import styles from './answer.module.css';
import home from './home-page.module.css';
import { PhotoViewer } from './photo-viewer';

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
  return (
    <Stack gap="md">
      <Text>{result.summary}</Text>
      <Reasons items={result.common_reasons} />
      <dl className={styles.list}>
        {result.ingredients.map(({ name, role }, index) => (
          <div key={index}>
            <dt>
              <span aria-hidden="true">{index + 1}</span>
              {name}
            </dt>
            <dd>{role}</dd>
          </div>
        ))}
      </dl>
      <details className={styles.raw}>
        <summary>
          Текст с этикетки <IconChevronDown size={18} aria-hidden="true" className={styles.arrow} />
        </summary>
        <Text size="sm" mt="sm">
          {result.label}
        </Text>
      </details>
    </Stack>
  );
}

function Breakdown({ result, limits }: { result: Result; limits: Result['limitations'] }) {
  const cautions = result.cautions.length;
  return (
    <Accordion
      multiple
      order={2}
      transitionDuration={0}
      classNames={{
        root: styles.breakdown,
        item: styles.item,
        control: styles.control,
        label: styles.label,
        icon: styles.icon,
      }}
    >
      <Accordion.Item value="ingredients">
        <Accordion.Control icon={<IconListDetails size={21} aria-hidden="true" />}>
          Ингредиенты · {result.ingredients.length}
        </Accordion.Control>
        <Accordion.Panel>
          <Ingredients result={result} />
        </Accordion.Panel>
      </Accordion.Item>
      <Accordion.Item value="cautions">
        <Accordion.Control
          icon={
            <IconZoomExclamation
              size={21}
              aria-hidden="true"
              className={cautions ? styles.caution : undefined}
            />
          }
        >
          Что может не подойти{cautions ? ' · ' + cautions : ''}
        </Accordion.Control>
        <Accordion.Panel>
          {cautions ? (
            <Reasons items={result.cautions} />
          ) : (
            <Text>
              В разборе нет отдельных замечаний. Индивидуальная реакция всё равно возможна.
            </Text>
          )}
        </Accordion.Panel>
      </Accordion.Item>
      <Accordion.Item value="limitations">
        <Accordion.Control icon={<IconInfoCircle size={21} aria-hidden="true" />}>
          Ограничения оценки
        </Accordion.Control>
        <Accordion.Panel>
          <Stack gap="sm">
            {limits.map((line) => (
              <Text key={line}>{line}</Text>
            ))}
            <Text c="dimmed" size="sm">
              При чтении этикетки возможны ошибки. Если вам важно исключить компонент, сверьтесь с
              упаковкой.
            </Text>
          </Stack>
        </Accordion.Panel>
      </Accordion.Item>
    </Accordion>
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
  const Status = verdictIcons[result.verdict];
  const showLimitation = result.verdict === 'unclear' || !result.reasons.length;
  const limits = showLimitation ? result.limitations.slice(1) : result.limitations;
  useEffect(() => {
    window.scrollTo(0, 0);
    heading.current?.focus({ preventScroll: true });
  }, []);
  return (
    <Stack gap="md" className={styles.result}>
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
          {showLimitation && <Text>{result.limitations[0]}</Text>}
          {!!result.reasons.length && <Reasons items={result.reasons} />}
          {original && <PhotoViewer original frame={original} />}
        </Stack>
      </Paper>
      <Breakdown result={result} limits={limits} />
      <Button
        variant="default"
        onClick={() => {
          reset();
          window.scrollTo(0, 0);
          document.getElementById('main-content')?.focus({ preventScroll: true });
        }}
        leftSection={<IconScan size={20} aria-hidden="true" />}
      >
        Проверить другой шампунь
      </Button>
      <Alternatives result={result} />
    </Stack>
  );
}
