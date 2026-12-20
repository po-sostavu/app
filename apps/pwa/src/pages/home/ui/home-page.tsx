import { useState } from 'react';

import { Anchor, Button, Paper, Stack, Text, Title } from '@mantine/core';
import { useNetwork } from '@mantine/hooks';
import { IconGift, IconRefresh, IconScan, IconShieldCheck } from '@tabler/icons-react';
import { Link } from 'react-router';

import { BalancePanel, useCheck } from '@/features/check';

import { useProfile } from '@/entities/profile';

import { record } from '@/shared/analytics';

import { Answer } from './answer';
import { Feedback } from './feedback';
import styles from './home-page.module.css';
import { PhotoPicker } from './photo-picker';
import { ProfileLink } from './profile-link';

function Disclosure() {
  return (
    <div className={styles.privacy}>
      <IconShieldCheck size={21} stroke={1.6} aria-hidden="true" />
      <Text size="sm" c="dimmed">
        До отправки фото остаётся на устройстве. OpenAI получит снимок для распознавания, составы и
        предпочтения для оценки. Бюджет учитываем сами. Для защиты от злоупотреблений сервис может
        хранить данные до 30 дней.{' '}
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
    </div>
  );
}

export function HomePage() {
  const [preparing, setPreparing] = useState(false);
  const { data: profile, isPending } = useProfile();
  const { online } = useNetwork();
  const {
    photo,
    choose,
    submit,
    busy,
    ticket,
    result,
    forget,
    code,
    outdated,
    reassess,
    canReassess,
    allowance,
  } = useCheck();
  if (result) return <Answer result={result} reset={forget} />;
  const showPicker = !ticket || !!photo;
  const needsUpdate = profile && outdated && canReassess && !code;
  const limitError = code === 'limit_exhausted';
  const canSend =
    photo &&
    profile &&
    !busy &&
    ((!ticket && !code) || (limitError && allowance.balance && !allowance.exhausted));
  return (
    <Stack gap="md">
      <Title order={1} className={styles.title}>
        Проверка шампуня
      </Title>
      <div className={styles.layout}>
        <ProfileLink />
        <Paper className={styles.card}>
          <Stack gap="md">
            {needsUpdate && (
              <>
                <Title order={2} className={styles.subtitle}>
                  Профиль изменился
                </Title>
                <Text>
                  Обновите оценку по прежней этикетке. OpenAI получит новые предпочтения и составы
                  шампуней. Фото не понадобится.
                </Text>
                <Button
                  onClick={() => reassess()}
                  disabled={!online}
                  leftSection={<IconRefresh size={20} aria-hidden="true" />}
                >
                  Обновить оценку бесплатно
                </Button>
                <Button onClick={forget} variant="default">
                  К новой проверке
                </Button>
              </>
            )}
            {showPicker && (
              <PhotoPicker
                photo={photo}
                onChange={choose}
                disabled={busy}
                onPreparing={setPreparing}
              />
            )}
            {!limitError && <Feedback online={online} />}
            {photo && !profile && !isPending && (
              <Button component={Link} to="/profile">
                Заполнить профиль
              </Button>
            )}
            {photo && !busy && (!ticket || limitError) && <Disclosure />}
            {!busy &&
              (allowance.exhausted || (limitError && !allowance.balance)) &&
              (showPicker || limitError) && (
                <Button
                  component={Link}
                  to="/limits"
                  leftSection={<IconGift size={20} aria-hidden="true" />}
                  onClick={() => record({ kind: 'limits_opened' })}
                >
                  {allowance.exhausted
                    ? 'Проверки закончились. Получить 20 бесплатно'
                    : 'Уточнить остаток'}
                </Button>
              )}
            {canSend && !allowance.exhausted && (
              <Button
                leftSection={<IconScan size={20} aria-hidden="true" />}
                disabled={!online || preparing}
                onClick={submit}
              >
                Проверить состав
              </Button>
            )}
            {limitError && !photo && (
              <Button variant="default" onClick={forget}>
                К новой проверке
              </Button>
            )}
          </Stack>
        </Paper>
        <BalancePanel />
      </div>
    </Stack>
  );
}
