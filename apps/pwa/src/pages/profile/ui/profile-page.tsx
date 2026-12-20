import { useState } from 'react';
import type { FormEvent } from 'react';

import {
  Alert,
  Button,
  Group,
  Loader,
  Modal,
  Paper,
  Stack,
  Text,
  Textarea,
  Title,
} from '@mantine/core';
import { useNetwork } from '@mantine/hooks';
import { IconCheck, IconDeviceMobile, IconScan, IconTrash } from '@tabler/icons-react';
import { Link, useNavigate } from 'react-router';

import { useCheck } from '@/features/check';

import {
  ProfileConflict,
  budgetLabel,
  budgetOptions,
  maxPreferences,
  preferencesError,
  useProfile,
} from '@/entities/profile';
import type { Budget, Profile } from '@/entities/profile';

import styles from './profile-page.module.css';

type Draft = { preferences: string; budget: Budget; revision: string | null };

function currentValues(profile: Profile | null): Draft {
  return profile ?? { preferences: '', budget: 0, revision: null };
}

export function ProfilePage() {
  const { data: profile, isPending, isError, refetch, changeProfile } = useProfile();
  const { canReassess, reassess, forget } = useCheck();
  const { online } = useNetwork();
  const navigate = useNavigate();
  const [draft, setDraft] = useState<Draft | null>(null);
  const [busy, setBusy] = useState(false);
  const [confirming, setConfirming] = useState(false);
  const [failure, setFailure] = useState('');
  const [notice, setNotice] = useState('');
  const [checked, setChecked] = useState(false);

  if (isPending) return <Loader aria-label="Открываем профиль" mx="auto" />;
  if (profile === undefined) {
    return (
      <Alert title="Не удалось открыть профиль" color="orange">
        Разрешите браузеру хранить данные сайта и повторите попытку.
        <Button display="block" mt="md" onClick={() => void refetch()}>
          Повторить
        </Button>
      </Alert>
    );
  }

  const values = draft ?? currentValues(profile);
  const stale = values.revision !== (profile?.revision ?? null);
  const error = preferencesError(values.preferences);
  const changed =
    !profile ||
    profile.preferences !== values.preferences.trim() ||
    profile.budget !== values.budget;

  const updateResult = !!profile && changed && !stale && canReassess;
  function edit(value: Partial<Draft>) {
    setDraft({ ...values, ...value });
    setFailure('');
    setNotice('');
  }

  async function save(remove: boolean) {
    if (busy || stale) return;
    if (!remove && error) {
      setChecked(true);
      document.getElementById('preferences')?.focus();
      return;
    }
    setFailure('');
    setNotice('');
    setBusy(true);
    try {
      const stored = await changeProfile(values.revision, remove ? null : values);
      if (remove) forget();
      if (stored && online && updateResult) {
        reassess(stored.revision);
        void navigate('/');
        return;
      }
      setDraft(null);
      setChecked(false);
      setNotice(remove ? 'Профиль удалён' : 'Профиль сохранён');
    } catch (reason) {
      if (reason instanceof ProfileConflict) {
        setDraft(values);
        await refetch();
      } else {
        setFailure(
          remove
            ? 'Не удалось удалить профиль. Попробуйте ещё раз.'
            : 'Не удалось сохранить профиль. Проверьте доступ к хранилищу браузера и повторите попытку.',
        );
      }
    } finally {
      setConfirming(false);
      setBusy(false);
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    void save(false);
  }

  return (
    <Stack className={styles.profile} gap="lg">
      <Stack gap="sm">
        <Title order={1} className={styles.title}>
          Мой профиль
        </Title>
        <Text c="dimmed">Укажите, какой шампунь вы ищете и сколько готовы потратить.</Text>
      </Stack>
      <Paper component="form" onSubmit={submit} className={styles.card}>
        <Stack gap="lg">
          <div>
            <Textarea
              id="preferences"
              label="Что для вас важно?"
              description="Не указывайте имя, контакты и другие личные данные."
              placeholder="Например, ищу шампунь без отдушки для сухих волос"
              value={values.preferences}
              onChange={(event) => edit({ preferences: event.currentTarget.value })}
              disabled={busy}
              rows={3}
              maxLength={maxPreferences * 2}
              size="md"
              radius="md"
              autoComplete="off"
              error={checked || [...values.preferences].length > maxPreferences ? error : null}
              classNames={{
                label: styles.label,
                description: styles.description,
                input: styles.input,
              }}
            />
            <Text size="xs" ta="right" mt="xs" c="dimmed">
              {[...values.preferences].length} / {maxPreferences}
            </Text>
          </div>
          <fieldset className={styles.fieldset} disabled={busy}>
            <legend className={styles.label}>Бюджет на один флакон</legend>
            <div className={styles.choices}>
              {budgetOptions.map((option) => (
                <label key={option} className={styles.option}>
                  <input
                    type="radio"
                    name="budget"
                    value={option}
                    checked={values.budget === option}
                    onChange={() => edit({ budget: option })}
                  />
                  <span>
                    {values.budget === option && (
                      <IconCheck size={17} stroke={2.2} aria-hidden="true" />
                    )}
                    {budgetLabel(option)}
                  </span>
                </label>
              ))}
            </div>
          </fieldset>
          {(isError || stale) && (
            <Alert
              color="orange"
              title={stale ? 'Профиль изменён в другой вкладке' : 'Не удалось обновить профиль'}
            >
              {stale
                ? 'Ваши правки ещё не сохранены. При загрузке новой версии они исчезнут.'
                : 'Проверьте доступ к данным браузера.'}
              <Button
                display="block"
                variant="default"
                mt="md"
                type="button"
                onClick={async () => {
                  const result = await refetch();
                  if (result.isSuccess && stale) {
                    setDraft(null);
                    setFailure('');
                    setChecked(false);
                  }
                }}
              >
                {stale ? 'Загрузить новую версию' : 'Повторить'}
              </Button>
            </Alert>
          )}
          {failure && (
            <Alert color="red" role="alert">
              {failure}
            </Alert>
          )}
          <Stack gap="sm" aria-live="polite">
            {notice && (
              <Group gap="sm" role="status">
                <IconCheck size={20} aria-hidden="true" />
                <Text fw={600}>{notice}</Text>
              </Group>
            )}
            {updateResult && (
              <Text c="dimmed" size="sm">
                {online
                  ? 'Бесплатно обновим оценку и подбор. OpenAI получит новые предпочтения и составы шампуней. Фото не отправляем.'
                  : 'Профиль сохранится без сети. Обновить оценку бесплатно можно будет на экране анализа, когда появится интернет.'}
              </Text>
            )}
            {profile && !changed && !stale ? (
              <Button
                component={Link}
                to="/"
                leftSection={<IconScan size={20} aria-hidden="true" />}
              >
                К анализу состава
              </Button>
            ) : (
              <Button type="submit" disabled={stale || busy} loading={busy && !confirming}>
                {online && updateResult
                  ? 'Сохранить и пересчитать'
                  : profile
                    ? 'Сохранить изменения'
                    : 'Сохранить профиль'}
              </Button>
            )}
          </Stack>
        </Stack>
      </Paper>
      <Group align="flex-start" wrap="nowrap" gap="md">
        <IconDeviceMobile size={24} stroke={1.6} aria-hidden="true" style={{ flexShrink: 0 }} />
        <Stack gap="xs">
          <Text fw={650}>Только в этом браузере</Text>
          <Text c="dimmed" size="sm">
            Очистка данных сайта удалит профиль. При проверке сервер получит ваш запрос и бюджет.
            OpenAI получит предпочтения и составы шампуней для оценки и сравнения.
          </Text>
        </Stack>
      </Group>
      {profile && (
        <Button
          variant="subtle"
          color="red"
          size="sm"
          leftSection={<IconTrash size={18} aria-hidden="true" />}
          disabled={busy || stale}
          onClick={() => {
            setDraft(values);
            setConfirming(true);
          }}
        >
          Удалить профиль
        </Button>
      )}
      <Modal
        opened={confirming}
        onClose={() => !busy && setConfirming(false)}
        centered
        size="sm"
        title="Удалить профиль?"
        closeButtonProps={{ 'aria-label': 'Закрыть' }}
      >
        <Stack>
          <Text>
            {stale
              ? 'В другой вкладке профиль изменился. Закройте окно и проверьте новую версию.'
              : 'Предпочтения и бюджет исчезнут из этого браузера. Остатки проверок сохранятся.'}
          </Text>
          <Button
            variant="default"
            disabled={busy}
            onClick={() => setConfirming(false)}
            data-autofocus
          >
            Отмена
          </Button>
          <Button color="red" loading={busy} disabled={stale} onClick={() => void save(true)}>
            Удалить
          </Button>
        </Stack>
      </Modal>
    </Stack>
  );
}
