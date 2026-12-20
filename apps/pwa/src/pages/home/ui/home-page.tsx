import { useState } from 'react';

import { Anchor, Paper, Stack, Text, Title } from '@mantine/core';

import type { LabelPhoto } from '../model/photo';
import styles from './home-page.module.css';
import { PhotoPicker } from './photo-picker';

export function HomePage() {
  const [photo, setPhoto] = useState<LabelPhoto | null>(null);
  return (
    <Stack gap="md">
      <Title order={1} className={styles.title}>
        Проверка шампуня
      </Title>
      <Paper className={styles.card}>
        <PhotoPicker photo={photo} onChange={setPhoto} />
      </Paper>
      <Text size="sm" c="dimmed">
        До отправки фото остаётся на устройстве. Для распознавания мы передадим его OpenAI. Для
        оценки сервис получит состав и текст предпочтений. Бюджет учитываем сами.{' '}
        <Anchor
          href="https://developers.openai.com/api/docs/guides/your-data"
          target="_blank"
          rel="noopener noreferrer"
          size="sm"
          underline="always"
        >
          Условия хранения
        </Anchor>
      </Text>
    </Stack>
  );
}
