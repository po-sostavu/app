import { useEffect, useRef } from 'react';

import { Button, Paper, Stack, Text, Title } from '@mantine/core';

import type { Result } from '@/features/check';

import styles from './home-page.module.css';

export function Answer({ result, reset }: { result: Result; reset: () => void }) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    heading.current?.focus();
  }, []);
  return (
    <Stack gap="md">
      <Paper className={styles.card}>
        <Stack gap="md">
          <Title ref={heading} order={1} tabIndex={-1} className={styles.title}>
            {result.conclusion}
          </Title>
          {result.reasons.map((item) => (
            <Text key={item.reason}>
              {item.reason}{' '}
              <strong>
                {item.basis === 'listed' ? 'На этикетке' : 'В списке нет'} — {item.fact}
              </strong>
            </Text>
          ))}
          {!result.reasons.length && <Text>{result.limitations[0]}</Text>}
          <Text c="dimmed" size="sm">
            {result.summary}
          </Text>
        </Stack>
      </Paper>
      <Button onClick={reset}>Проверить другой шампунь</Button>
    </Stack>
  );
}
