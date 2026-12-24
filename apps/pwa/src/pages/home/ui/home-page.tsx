import { useState } from 'react';

import { Anchor, Button, Notification, Paper, Stack, Text, Title } from '@mantine/core';
import { useNetwork } from '@mantine/hooks';
import { IconRefresh, IconScan, IconShoppingBag, IconUserCircle } from '@tabler/icons-react';
import { Link } from 'react-router';

import { useCheck } from '@/features/check';
import { LoginDialog } from '@/features/login';

import { useProfile } from '@/entities/profile';

import { Answer } from './answer';
import { Feedback } from './feedback';
import styles from './home-page.module.css';
import { PhotoPicker } from './photo-picker';

function Disclosure() {
  return (
    <Text size="sm" c="dimmed" className={styles.privacy}>
      Внешний сервис обработает фото, составы и пожелания. Он может хранить данные{' '}
      <Anchor
        href="https://developers.openai.com/api/docs/guides/your-data"
        target="_blank"
        rel="noopener noreferrer"
        size="sm"
        aria-label="до 30 дней. Условия и исключения, в новой вкладке"
        underline="always"
      >
        до 30 дней
      </Anchor>
      .
    </Text>
  );
}

export function HomePage() {
  const [preparing, setPreparing] = useState(false);
  const [loginOpen, setLoginOpen] = useState(false);
  const { data: profile, isPending, isError } = useProfile();
  const { online } = useNetwork();
  const {
    photo,
    choose,
    submit,
    busy,
    ticket,
    result,
    original,
    forget,
    code,
    outdated,
    reassess,
    canReassess,
    allowance,
    needsLogin,
  } = useCheck();
  if (result) return <Answer result={result} original={original} reset={forget} />;
  const limitError = code === 'limit_exhausted' || code === 'login_required';
  const empty = !needsLogin && (allowance.exhausted || (limitError && !allowance.balance));
  const ready = (!ticket && !code) || limitError;
  const showPicker = !ticket || !!photo;
  const canSend = !needsLogin && !!(photo && profile && !empty && ready);

  if (busy) return <Feedback online={online} />;

  if (profile && outdated && canReassess && !code)
    return (
      <Stack className={styles.flow}>
        <Title order={1} className={styles.title}>
          Профиль изменился
        </Title>
        <Text>Внешний сервис учтёт новые пожелания и составы шампуней. Фото не понадобится.</Text>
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
      </Stack>
    );

  return (
    <Stack className={styles.flow}>
      <Paper className={styles.check} data-empty={!photo && showPicker}>
        <Stack gap="var(--app-control-gap)" className={styles.actions}>
          {showPicker ? (
            <PhotoPicker photo={photo} onChange={choose} onPreparing={setPreparing} />
          ) : (
            <Title order={1} className={styles.title}>
              Проверка шампуня
            </Title>
          )}
          {!limitError && <Feedback online={online} />}
          {empty && (showPicker || limitError) ? (
            <Button
              component={Link}
              to="/limits"
              leftSection={<IconShoppingBag size={20} aria-hidden="true" />}
            >
              {allowance.exhausted ? 'Проверки закончились. Выбрать пакет' : 'Уточнить остаток'}
            </Button>
          ) : (
            canSend && (
              <>
                <Disclosure />
                <Button
                  leftSection={<IconScan size={20} aria-hidden="true" />}
                  disabled={!online || preparing}
                  onClick={submit}
                >
                  Проверить состав
                </Button>
              </>
            )
          )}
          {limitError && !photo && (
            <Button variant="default" onClick={forget}>
              К новой проверке
            </Button>
          )}
          {showPicker &&
            (needsLogin || !profile) &&
            !isPending &&
            !empty &&
            (needsLogin && !isError ? (
              <Button
                leftSection={<IconUserCircle size={20} aria-hidden="true" />}
                variant={photo ? 'filled' : 'subtle'}
                disabled={preparing}
                aria-haspopup="dialog"
                onClick={() => setLoginOpen(true)}
              >
                Войти для проверки
              </Button>
            ) : (
              <>
                {isError ? (
                  <Notification color="red" withCloseButton={false}>
                    Не удалось открыть профиль. Попробуйте ещё раз.
                  </Notification>
                ) : (
                  photo && (
                    <Text ta="center" size="sm" c="dimmed">
                      Расскажите, какой шампунь вы ищете.
                    </Text>
                  )
                )}
                <Button
                  component={Link}
                  to="/profile"
                  state={{ from: 'analysis' }}
                  display="grid"
                  variant={photo ? 'filled' : 'subtle'}
                  aria-disabled={preparing}
                  onClick={(event) => {
                    if (preparing) event.preventDefault();
                  }}
                >
                  {isError ? 'Открыть профиль' : 'Заполнить профиль'}
                </Button>
              </>
            ))}
        </Stack>
      </Paper>
      <LoginDialog opened={loginOpen} onClose={() => setLoginOpen(false)} />
    </Stack>
  );
}
