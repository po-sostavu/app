import { useRef, useState } from 'react';
import type { FormEvent } from 'react';

import {
  ActionIcon,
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
import {
  IconArrowsVertical,
  IconBrandVk,
  IconBrandYandex,
  IconCheck,
  IconFold,
  IconScan,
  IconShare,
  IconTrash,
} from '@tabler/icons-react';
import { Link, useLocation, useNavigate } from 'react-router';

import { useCheck } from '@/features/check';

import {
  ProfileConflict,
  TransferUnavailable,
  budgetOptions,
  categoryLabels,
  maxPreferences,
  preferencesError,
  sameBudget,
  selectCategory,
  useProfile,
} from '@/entities/profile';
import type { Budget, DemoProvider, Profile } from '@/entities/profile';

import styles from './profile-page.module.css';
import { ImportDialog, ShareDialog } from './transfer';
import type { Share } from './transfer';

type Draft = { preferences: string; budget: Budget; revision: string | null };

function currentValues(profile: Profile | null): Draft {
  return profile ?? { preferences: '', budget: [], revision: null };
}

export function ProfilePage() {
  const {
    data: profile,
    isPending,
    isError,
    refetch,
    changeProfile,
    provider,
    legacy,
    update,
    revision,
  } = useProfile();
  const { canReassess, reassess, forget, photo } = useCheck();
  const from = useLocation().state?.from;
  const login = useRef<HTMLButtonElement>(null);
  const { online } = useNetwork();
  const navigate = useNavigate();
  const [draft, setDraft] = useState<Draft | null>(null);
  const [busy, setBusy] = useState(false);
  const [confirming, setConfirming] = useState(false);
  const [failure, setFailure] = useState('');
  const [notice, setNotice] = useState('');
  const [share, setShare] = useState<Share | null>(null);
  const preferences = useRef<HTMLTextAreaElement>(null);
  const [expanded, setExpanded] = useState(false);
  const [checked, setChecked] = useState(false);

  if (isPending) return <Loader aria-label="Открываем профиль" mx="auto" />;
  if (profile === undefined) {
    return (
      <Alert title="Не удалось открыть профиль" color="orange">
        Проверьте подключение к сети и разрешите браузеру сохранять cookie.
        <Button display="block" mt="md" onClick={() => void refetch()}>
          Повторить
        </Button>
      </Alert>
    );
  }

  const values = draft ?? currentValues(profile);
  const length = [...values.preferences].length;
  const stale = values.revision !== (profile?.revision ?? null);
  const error = preferencesError(values.preferences);
  const changed =
    !profile ||
    profile.preferences !== values.preferences.trim() ||
    !sameBudget(profile.budget, values.budget);

  const resizeLabel = expanded ? 'Уменьшить высоту поля' : 'Увеличить высоту поля';
  const updateResult = !!profile && changed && !stale && canReassess;
  function edit(value: Partial<Draft>) {
    setDraft({ ...values, ...value });
    setFailure('');
    setNotice('');
  }

  function showSuccess(text: string, cleanupFailed: boolean) {
    setDraft(null);
    setChecked(false);
    setNotice(text);
    if (cleanupFailed)
      setFailure(
        'Настройки на сервере сохранены. Не удалось убрать прежнюю запись с этого устройства.',
      );
  }
  async function account(action: DemoProvider | 'share' | 'import', token = '') {
    if (busy || stale) throw new Error('Сначала загрузите текущую версию профиля.');
    setBusy(true);
    setFailure('');
    setNotice('');
    try {
      if (action === 'share') {
        const result = await update({ action });
        if (!result.token || !result.expires) throw new Error();
        setShare({
          url: location.origin + '/profile#transfer=' + result.token,
          expires: result.expires,
        });
      } else if (action === 'import') {
        const result = await update({ action, token });
        showSuccess('Настройки перенесены', result.cleanupFailed);
      } else {
        const include = !!profile || !!values.preferences.trim() || values.budget.length > 0;
        if (include && error) {
          setChecked(true);
          preferences.current?.focus();
          return;
        }
        const result = await update({
          action: 'login',
          provider: action,
          value: include ? values : undefined,
        });
        showSuccess('Вход выполнен', result.cleanupFailed);
        if (!result.cleanupFailed) {
          if (from === 'limits') void navigate('/limits', { replace: true });
          else if (result.state.profile && (from === 'analysis' || photo))
            void navigate('/', { replace: from === 'analysis' });
          else if (!result.state.profile) preferences.current?.focus();
        }
      }
    } catch (e) {
      if (e instanceof ProfileConflict) {
        setDraft(values);
        await refetch();
      }
      const message =
        e instanceof TransferUnavailable
          ? 'Ссылка недоступна. Попросите владельца создать новую.'
          : e instanceof ProfileConflict
            ? 'Профиль изменился. Загрузите текущую версию.'
            : 'Не удалось выполнить действие. Проверьте подключение и повторите попытку.';
      if (action === 'import') throw new Error(message, { cause: e });
      setFailure(message);
    } finally {
      setBusy(false);
    }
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
      const result = await changeProfile(values.revision, remove ? null : values);
      const stored = result.state.profile;
      if (remove) forget();
      if (stored && online && updateResult) {
        reassess(stored.revision);
        void navigate('/');
        return;
      }
      showSuccess(remove ? 'Профиль удалён' : 'Профиль сохранён', result.cleanupFailed);
      if (stored && provider !== 'guest' && from === 'analysis' && photo && !result.cleanupFailed)
        void navigate('/', { replace: true });
    } catch (reason) {
      if (reason instanceof ProfileConflict) {
        setDraft(values);
        await refetch();
      } else {
        setFailure(
          remove
            ? 'Не удалось удалить профиль. Попробуйте ещё раз.'
            : 'Не удалось сохранить профиль. Проверьте подключение и повторите попытку.',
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
    <Stack className={styles.profile} gap="md">
      <Group justify="space-between" gap="xs">
        <Title order={1} className={styles.title}>
          Мой профиль
        </Title>
        {(profile || revision) && (
          <ActionIcon
            size={44}
            variant="subtle"
            color="red"
            aria-label="Удалить профиль"
            title="Удалить профиль"
            disabled={busy || stale}
            onClick={() => {
              setDraft(values);
              setConfirming(true);
            }}
          >
            <IconTrash size={20} aria-hidden="true" />
          </ActionIcon>
        )}
      </Group>
      <Paper p="md" radius="lg">
        <Stack gap="sm">
          {provider === 'guest' ? (
            <>
              <Text fw={700}>Вход в профиль</Text>
              <Text size="sm" c="dimmed">
                Для проверки состава выберите способ входа. Доступ к аккаунтам не запрашиваем.
              </Text>
              <Group grow wrap="nowrap" gap="sm">
                <Button
                  px="xs"
                  variant="light"
                  ref={login}
                  leftSection={<IconBrandVk size={21} />}
                  disabled={busy || stale || !online}
                  onClick={() => void account('vk')}
                >
                  VK
                </Button>
                <Button
                  px="xs"
                  variant="light"
                  leftSection={<IconBrandYandex size={21} />}
                  disabled={busy || stale || !online}
                  onClick={() => void account('yandex')}
                >
                  Яндекс
                </Button>
              </Group>
            </>
          ) : (
            <Group gap="xs">
              {provider === 'vk' ? <IconBrandVk size={22} /> : <IconBrandYandex size={22} />}
              <Text fw={700}>Способ входа — {provider === 'vk' ? 'VK' : 'Яндекс'}</Text>
            </Group>
          )}
          <Text size="sm" c="dimmed">
            Настройки доступны в этом браузере, пока действует сессия.
          </Text>
          {legacy && (
            <Alert color="eco" title="На устройстве есть профиль">
              При сохранении или входе перенесём ваши настройки на сервер и удалим копию с
              устройства.
            </Alert>
          )}
          {profile && !legacy && (
            <Button
              leftSection={<IconShare size={18} />}
              variant="default"
              disabled={busy || stale || changed || !online}
              onClick={() => void account('share')}
            >
              Поделиться профилем
            </Button>
          )}
          {profile && !legacy && changed && (
            <Text size="sm" c="dimmed">
              Чтобы поделиться изменениями, сохраните профиль.
            </Text>
          )}
        </Stack>
      </Paper>
      <ImportDialog
        replace={!!profile || !!draft}
        busy={busy}
        apply={(token) => account('import', token)}
      />
      <ShareDialog share={share} close={() => setShare(null)} />
      <Paper component="form" onSubmit={submit} className={styles.card}>
        <Stack gap="md">
          <div className={styles.preferences}>
            <Textarea
              ref={preferences}
              id="preferences"
              label="Что для вас важно?"
              description="Не указывайте личные данные."
              placeholder="Например, для сухих волос, без отдушки"
              value={values.preferences}
              onChange={(event) => edit({ preferences: event.currentTarget.value })}
              disabled={busy}
              rows={expanded ? 9 : 4}
              resize="vertical"
              maxLength={maxPreferences * 2}
              size="md"
              radius="md"
              autoComplete="off"
              error={checked || length > maxPreferences ? error : null}
              classNames={{
                label: styles.label,
                description: styles.description,
                input: styles.input,
              }}
            />
            <ActionIcon
              className={styles.resize}
              type="button"
              variant="subtle"
              size={44}
              aria-controls="preferences"
              aria-label={resizeLabel}
              title={resizeLabel}
              disabled={busy}
              onClick={() => {
                preferences.current?.style.removeProperty('height');
                setExpanded(!expanded);
              }}
            >
              {expanded ? (
                <IconFold size={20} aria-hidden="true" />
              ) : (
                <IconArrowsVertical size={20} aria-hidden="true" />
              )}
            </ActionIcon>
            {length >= maxPreferences - 100 && (
              <Text size="xs" ta="right" mt="xs" c="dimmed">
                {length} / {maxPreferences}
              </Text>
            )}
          </div>
          <fieldset className={styles.fieldset} disabled={busy} aria-describedby="price-help">
            <legend className={styles.label}>Ценовые категории</legend>
            <Text id="price-help" size="sm" c="dimmed" className={styles.description}>
              Можно выбрать несколько категорий. Сравниваем цены за 100 мл.
            </Text>
            <Group justify="space-between" gap="xs" mb="xs" wrap="nowrap">
              <Text size="sm" fw={600} aria-live="polite">
                {values.budget.length === budgetOptions.length
                  ? 'Выбраны все категории'
                  : values.budget.length
                    ? `Выбрано ${values.budget.length} из ${budgetOptions.length}`
                    : 'При сохранении выберем все категории'}
              </Text>
              <Button
                type="button"
                size="compact-sm"
                mih={44}
                px="xs"
                variant="subtle"
                style={{ flexShrink: 0 }}
                onClick={() =>
                  edit({
                    budget: values.budget.length === budgetOptions.length ? [] : budgetOptions,
                  })
                }
              >
                {values.budget.length === budgetOptions.length ? 'Снять все' : 'Выбрать все'}
              </Button>
            </Group>
            <div className={styles.choices}>
              {budgetOptions.map((option) => (
                <label key={option} className={styles.option}>
                  <input
                    type="checkbox"
                    name="budget"
                    value={option}
                    checked={values.budget.includes(option)}
                    onChange={(event) => {
                      edit({
                        budget: selectCategory(values.budget, option, event.currentTarget.checked),
                      });
                    }}
                  />
                  <span>{categoryLabels[option]}</span>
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
                : 'Проверьте подключение к сети.'}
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
                  ? 'Пересчёт бесплатный. Внешний сервис получит пожелания и составы без фото.'
                  : 'Для сохранения и пересчёта нужно подключение к сети.'}
              </Text>
            )}
            {profile && !legacy && !changed && !stale ? (
              provider === 'guest' ? (
                <Button
                  type="button"
                  onClick={() => {
                    login.current?.focus();
                    login.current?.scrollIntoView({ block: 'center' });
                  }}
                >
                  Выбрать способ входа
                </Button>
              ) : (
                <Button
                  component={Link}
                  to="/"
                  leftSection={<IconScan size={20} aria-hidden="true" />}
                >
                  К анализу состава
                </Button>
              )
            ) : (
              <Button
                type="submit"
                disabled={stale || busy || !online}
                loading={busy && !confirming}
              >
                {online && updateResult
                  ? 'Сохранить и пересчитать'
                  : legacy
                    ? 'Перенести профиль'
                    : profile
                      ? 'Сохранить изменения'
                      : 'Сохранить профиль'}
              </Button>
            )}
          </Stack>
        </Stack>
      </Paper>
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
              : legacy
                ? 'Настройки исчезнут с этого устройства. Остаток проверок сохранится.'
                : 'Удалим профиль с сервера. Ссылка перестанет действовать. Остаток проверок сохранится.'}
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
