import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';

import {
  ActionIcon,
  Button,
  Group,
  Loader,
  Modal,
  Notification,
  Paper,
  Stack,
  Text,
  Textarea,
  Title,
} from '@mantine/core';
import { useNetwork } from '@mantine/hooks';
import {
  IconArrowsVertical,
  IconFold,
  IconLogout,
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
import type { Budget, Profile } from '@/entities/profile';

import { useNotify } from '@/shared/ui';

import styles from './profile-page.module.css';
import { ImportDialog, ShareDialog } from './transfer';
import type { Share } from './transfer';

type Draft = { preferences: string; budget: Budget; revision: string | null };

function currentValues(profile: Profile | null): Draft {
  return profile ?? { preferences: '', budget: budgetOptions, revision: null };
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
  const { canReassess, reassess, photo, busy: checking, allowance } = useCheck();
  const from = useLocation().state?.from;
  const { online } = useNetwork();
  const navigate = useNavigate();
  const [draft, setDraft] = useState<Draft | null>(null);
  const [pending, setPending] = useState('');
  const busy = !!pending;
  const [confirming, setConfirming] = useState(false);
  const notify = useNotify();
  const [share, setShare] = useState<Share | null>(null);
  const [sharing, setSharing] = useState(false);
  const preferences = useRef<HTMLTextAreaElement>(null);
  const editor = useRef<HTMLDivElement>(null);
  const [expanded, setExpanded] = useState(false);
  const [checked, setChecked] = useState(false);

  useEffect(() => {
    const viewport = window.visualViewport;
    if (!viewport) return;
    const adjust = () => {
      const field = preferences.current;
      const form = editor.current;
      if (!field || !form) return;
      const inset = window.innerHeight - viewport.height;
      if (viewport.scale !== 1 || inset <= 0) {
        form.style.removeProperty('--keyboard-inset');
        return;
      }
      if (document.activeElement !== field) return;
      // Keep the layout intact. Scroll only the part hidden behind the keyboard.
      form.style.setProperty('--keyboard-inset', inset + 'px');
      const main = field.closest('main');
      if (!main) return;
      const bounds = field.getBoundingClientRect();
      const top = Math.max(main.getBoundingClientRect().top, viewport.offsetTop);
      const hidden = bounds.bottom + 12 - (viewport.offsetTop + viewport.height);
      const distance = Math.min(hidden, bounds.top - top - 12);
      if (distance > 0) main.scrollBy(0, distance);
    };
    viewport.addEventListener('resize', adjust);
    return () => viewport.removeEventListener('resize', adjust);
  }, []);

  if (isPending) return <Loader aria-label="Открываем профиль" mx="auto" />;
  if (profile === undefined) {
    return (
      <Notification withCloseButton={false} title="Не удалось открыть профиль" color="red">
        Проверьте подключение к интернету.
        <Button display="block" mt="md" onClick={() => void refetch()}>
          Повторить
        </Button>
      </Notification>
    );
  }

  if (!provider || provider === 'guest') return null;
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
  }

  function showSuccess(text: string, cleanupFailed: boolean) {
    setDraft(null);
    setChecked(false);
    if (cleanupFailed) notify('error', text + '. Не удалось удалить старую копию с устройства.');
    else notify('success', text);
  }
  async function account(action: 'share' | 'import' | 'logout', token = '') {
    if (busy || (stale && action !== 'logout')) throw new Error('Сначала обновите профиль.');
    setPending(action);
    try {
      if (action === 'logout') {
        await update({ action });
        notify('success', 'Вы вышли из профиля');
      } else if (action === 'share') {
        const result = await update({ action });
        if (!result.token || !result.expires) throw new Error();
        setShare({
          url: location.origin + '/profile#transfer=' + result.token,
          expires: result.expires,
        });
        setSharing(true);
      } else {
        const result = await update({ action, token });
        showSuccess('Настройки перенесены', result.cleanupFailed);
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
      notify('error', message);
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
    setPending(remove ? 'delete' : 'save');
    try {
      const result = await changeProfile(values.revision, remove ? null : values);
      const stored = result.state.profile;
      showSuccess(remove ? 'Профиль удалён' : 'Профиль сохранён', result.cleanupFailed);
      if (stored && online && updateResult) {
        reassess(stored.revision);
        void navigate('/');
        return;
      }
      if (stored && from === 'analysis' && photo && !result.cleanupFailed)
        void navigate('/', { replace: true });
    } catch (reason) {
      if (reason instanceof ProfileConflict) {
        setDraft(values);
        await refetch();
      } else {
        notify(
          'error',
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

  return (
    <Stack ref={editor} className={styles.profile} gap="sm">
      <Group justify="space-between" gap="xs">
        <Title order={1} className={styles.title}>
          Профиль
        </Title>
        {profile && !legacy && (
          <ActionIcon
            size={44}
            aria-label="Поделиться профилем"
            title="Поделиться профилем"
            variant="subtle"
            disabled={busy || stale || changed || !online}
            onClick={() => void account('share')}
          >
            <IconShare size={20} aria-hidden="true" />
          </ActionIcon>
        )}
      </Group>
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
        <Stack gap="sm" className={styles.fields}>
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
              rows={expanded ? 9 : 3}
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
          <fieldset className={styles.fieldset} disabled={busy} aria-labelledby="price-label">
            <Group justify="space-between" gap="xs" mb="xs" wrap="nowrap">
              <div>
                <div id="price-label" className={styles.label}>
                  Цена за 100 мл
                </div>
                <Text size="sm" fw={600} aria-live="polite">
                  {values.budget.length === budgetOptions.length
                    ? 'Выбраны все категории'
                    : values.budget.length
                      ? `Выбрано ${values.budget.length} из ${budgetOptions.length}`
                      : 'Без выбора отметим все'}
                </Text>
              </div>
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
            <Notification
              withCloseButton={false}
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
                    setChecked(false);
                  }
                }}
              >
                {stale ? 'Загрузить новую версию' : 'Повторить'}
              </Button>
            </Notification>
          )}
          <Stack gap="sm" aria-live="polite">
            {updateResult && (
              <Text c="dimmed" size="sm">
                {online
                  ? 'Пересчёт бесплатный. Внешний сервис получит пожелания и составы без фото.'
                  : 'Для сохранения и пересчёта нужно подключение к сети.'}
              </Text>
            )}
            {profile && !legacy && !changed && !stale ? (
              <Button
                component={Link}
                to="/"
                className={styles.analysis}
                leftSection={<IconScan size={20} aria-hidden="true" />}
              >
                К анализу состава
              </Button>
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
      <Group justify="space-between" gap="xs">
        <Button
          variant="subtle"
          size="compact-sm"
          mih={44}
          px="sm"
          leftSection={<IconLogout size={18} aria-hidden="true" />}
          loading={pending === 'logout'}
          disabled={busy || checking || allowance.claiming || !online}
          onClick={() => void account('logout')}
        >
          Выйти
        </Button>
        {(profile || revision) && (
          <Button
            variant="subtle"
            color="red"
            mih={44}
            px="sm"
            size="compact-sm"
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
      </Group>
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
