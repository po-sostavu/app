import { useState } from 'react';

import { Anchor, Button, Group, Paper, Stack, Text, Title } from '@mantine/core';
import { useNetwork } from '@mantine/hooks';
import { IconChevronRight, IconScan, IconUserCircle } from '@tabler/icons-react';
import { Link } from 'react-router';

import { useCheck } from '@/features/check';

import { budgetLabel, useProfile } from '@/entities/profile';

import { Answer } from './answer';
import { Feedback } from './feedback';
import styles from './home-page.module.css';
import { PhotoPicker } from './photo-picker';

export function HomePage() {
  const [preparing, setPreparing] = useState(false);
  const { data: profile, isPending } = useProfile();
  const { online } = useNetwork();
  const { photo, choose, submit, busy, ticket, result, forget, code, outdated } = useCheck();
  if (result) return <Answer result={result} reset={forget} />;
  return (
    <Stack gap="md">
      <Title order={1} className={styles.title}>
        Проверка шампуня
      </Title>
      {profile && outdated && !busy && !code && (
        <Paper className={styles.card}>
          <Stack>
            <Text>
              Профиль изменился. Предыдущая оценка больше не подходит для новых предпочтений.
            </Text>
            <Button onClick={forget}>К новой проверке</Button>
          </Stack>
        </Paper>
      )}
      <Anchor component={Link} to="/profile" className={styles.profile} underline="never">
        <IconUserCircle size={26} stroke={1.6} aria-hidden="true" />
        <div>
          <Text fw={700}>
            {isPending ? 'Открываем профиль…' : profile ? 'Ваши предпочтения' : 'Заполните профиль'}
          </Text>
          <Text size="sm" c="dimmed" lineClamp={2}>
            {profile
              ? profile.preferences + ' · ' + budgetLabel(profile.budget)
              : 'Укажите, какой шампунь вы ищете и сколько готовы потратить.'}
          </Text>
        </div>
        <IconChevronRight size={20} aria-hidden="true" />
      </Anchor>
      {(!ticket || photo || busy || code) && (
        <Paper className={styles.card}>
          <Stack gap="md">
            {(!ticket || photo) && (
              <PhotoPicker
                photo={photo}
                onChange={choose}
                disabled={busy}
                onPreparing={setPreparing}
              />
            )}
            <Feedback online={online} />
            {photo && !profile && !isPending && (
              <Button component={Link} to="/profile">
                Заполнить профиль
              </Button>
            )}
          </Stack>
        </Paper>
      )}
      {(!ticket || photo) && (
        <>
          <Text size="sm" c="dimmed">
            До отправки фото остаётся на устройстве. OpenAI получит снимок для распознавания,
            составы и предпочтения для оценки. Бюджет учитываем сами. Для защиты от злоупотреблений
            сервис может хранить данные до 30 дней.{' '}
            <Anchor
              href="https://developers.openai.com/api/docs/guides/your-data"
              target="_blank"
              rel="noopener noreferrer"
              size="sm"
              underline="always"
            >
              Условия и исключения
            </Anchor>
          </Text>
          {photo && profile && !busy && !code && !ticket && (
            <Group grow>
              <Button
                radius="md"
                leftSection={<IconScan size={20} />}
                disabled={!online || preparing}
                onClick={submit}
              >
                Проверить состав
              </Button>
            </Group>
          )}
        </>
      )}
    </Stack>
  );
}
