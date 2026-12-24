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
  IconCheck,
  IconFold,
  IconLogout,
  IconScan,
  IconShare,
  IconTrash,
} from '@tabler/icons-react';
import { Link, useLocation, useNavigate } from 'react-router';

import { useCheck } from '@/features/check';
import { LoginOptions, ProviderIcon } from '@/features/login';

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
  const account = useProfile();
  // Clear drafts, links and open dialogs on sign-out, including in another tab.
  return <ProfileEditor key={account.provider} accountState={account} />;
}

function ProfileEditor({ accountState }: { accountState: ReturnType<typeof useProfile> }) {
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
  } = accountState;
  const { canReassess, reassess, forget, photo, busy: checking, allowance } = useCheck();
  const from = useLocation().state?.from;
  const login = useRef<HTMLButtonElement>(null);
  const { online } = useNetwork();
  const navigate = useNavigate();
  const [draft, setDraft] = useState<Draft | null>(null);
  const [pending, setPending] = useState('');
  const busy = !!pending;
  const [confirming, setConfirming] = useState(false);
  const [failure, setFailure] = useState('');
  const [notice, setNotice] = useState('');
  const [share, setShare] = useState<Share | null>(null);
  const [sharing, setSharing] = useState(false);
  const preferences = useRef<HTMLTextAreaElement>(null);
  const [expanded, setExpanded] = useState(false);
  const [checked, setChecked] = useState(false);

  if (isPending) return <Loader aria-label="Открываем профиль" mx="auto" />;
  if (profile === undefined) {
    return (
      <Alert title="Не удалось открыть профиль" color="orange">
        Проверьте подключение к интернету.
        <Button display="block" mt="md" onClick={() => void refetch()}>
          Повторить
        </Button>
      </Alert>
    );
  }

  const signedIn = provider === 'vk' || provider === 'yandex';
  const signedOut = !signedIn && !!revision && !profile;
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
    if (cleanupFailed) setFailure('Не удалось удалить старую копию профиля с устройства.');
  }
  async function account(action: DemoProvider | 'share' | 'import' | 'logout', token = '') {
    if (busy || (stale && action !== 'logout')) throw new Error('Сначала обновите профиль.');
    setPending(action);
    setFailure('');
    setNotice('');
    try {
      if (action === 'logout') {
        await update({ action });
      } else if (action === 'share') {
        const result = await update({ action });
        if (!result.token || !result.expires) throw new Error();
        setShare({
          url: location.origin + '/profile#transfer=' + result.token,
          expires: result.expires,
        });
        setSharing(true);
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
        if (!result.cleanupFailed && result.state.profile && from === 'analysis' && photo)
          void navigate('/', { replace: true });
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
            : action === 'logout'
              ? 'Не удалось выйти. Попробуйте ещё раз.'
              : 'Проверьте подключение к интернету и попробуйте ещё раз.';
      if (action === 'import') throw new Error(message, { cause: e });
      setFailure(message);
    } finally {
      setPending('');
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
    setPending(remove ? 'delete' : 'save');
    try {
      const result = await changeProfile(values.revision, remove ? null : values);
      const stored = result.state.profile;
      if (remove && !signedIn) forget();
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
      setPending('');
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    void save(false);
  }

  const header = (
    <>
      <Title order={1} className={styles.title}>
        Мой профиль
      </Title>
      <Paper p="md" radius="lg">
        <Stack gap="sm">
          {signedIn ? (
            <Group justify="space-between" gap="xs" wrap="nowrap">
              <Group gap="sm" wrap="nowrap">
                <ProviderIcon provider={provider} />
                <Text fw={700}>{provider === 'vk' ? 'VK' : 'Яндекс'}</Text>
              </Group>
              <Button
                variant="subtle"
                leftSection={<IconLogout size={19} aria-hidden="true" />}
                loading={pending === 'logout'}
                disabled={busy || checking || allowance.claiming || !online}
                onClick={() => void account('logout')}
              >
                Выйти
              </Button>
            </Group>
          ) : (
            <>
              <Text fw={700}>Войти в профиль</Text>
              <LoginOptions
                firstButton={login}
                disabled={busy || stale || !online}
                onLogin={(method) => void account(method)}
              />
            </>
          )}
          {legacy && (
            <Alert color="eco">
              Войдите или сохраните профиль, чтобы перенести ваши настройки.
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
      {failure && (
        <Alert color="red" role="alert">
          {failure}
        </Alert>
      )}
    </>
  );

  if (signedOut)
    return (
      <Stack className={styles.profile} gap="md">
        {header}
      </Stack>
    );

  return (
    <Stack className={styles.profile} gap="md">
      {header}
      <ImportDialog
        replace={!!profile || !!draft}
        busy={busy}
        apply={(token) => account('import', token)}
      />
      <ShareDialog
        share={share}
        opened={sharing}
        close={() => setSharing(false)}
        clear={() => setShare(null)}
      />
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
              Сравниваем цены за 100 мл. Выберите одну или несколько категорий.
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
                loading={pending === 'save'}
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
      {(profile || revision) && (
        <Button
          variant="subtle"
          color="red"
          leftSection={<IconTrash size={19} aria-hidden="true" />}
          disabled={busy || stale || checking || allowance.claiming || (!legacy && !online)}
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
              ? 'Профиль изменился. Проверьте его перед удалением.'
              : 'Восстановить профиль не получится.'}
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
