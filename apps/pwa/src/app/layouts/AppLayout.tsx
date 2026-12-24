import { useEffect, useLayoutEffect, useRef } from 'react';

import {
  ActionIcon,
  Anchor,
  AppShell,
  Group,
  Menu,
  Stack,
  Text,
  useComputedColorScheme,
  useMantineColorScheme,
} from '@mantine/core';
import {
  IconCheck,
  IconDeviceDesktop,
  IconMoon,
  IconScan,
  IconStack2,
  IconSun,
  IconUserCheck,
  IconUserCircle,
} from '@tabler/icons-react';
import { Link, NavLink, Outlet, useLocation } from 'react-router';

import { InstallAppButton } from '@/features/install-app';

import { useProfile, useProfileSync } from '@/entities/profile';

import { record } from '@/shared/analytics';

import { PwaStatus } from '../pwa/PwaStatus';
import styles from './AppLayout.module.css';

const schemes = [
  { id: 'auto', title: 'Как на устройстве', icon: IconDeviceDesktop },
  { id: 'light', title: 'Светлая', icon: IconSun },
  { id: 'dark', title: 'Тёмная', icon: IconMoon },
] as const;

function ThemeMenu() {
  const { colorScheme, setColorScheme } = useMantineColorScheme();
  const scheme = useComputedColorScheme('light');
  const Icon = scheme === 'dark' ? IconMoon : IconSun;
  useEffect(() => {
    document
      .querySelector('meta[name="theme-color"]')
      ?.setAttribute('content', scheme === 'dark' ? '#101b17' : '#f7f9f5');
  }, [scheme]);
  return (
    <Menu
      position="bottom-end"
      radius="lg"
      shadow="sm"
      width={235}
      withinPortal={false}
      withInitialFocusPlaceholder={false}
      classNames={{ item: styles.themeItem }}
      returnFocus
    >
      <Menu.Target>
        <ActionIcon
          className={styles.themeButton}
          size={44}
          variant="subtle"
          aria-label="Выбрать тему"
        >
          <Icon stroke={1.7} size={23} aria-hidden="true" />
        </ActionIcon>
      </Menu.Target>
      <Menu.Dropdown>
        <Menu.Label aria-hidden="true">Оформление</Menu.Label>
        {schemes.map(({ id, title, icon: OptionIcon }) => (
          <Menu.Item
            key={id}
            data-autofocus={colorScheme === id ? true : undefined}
            mih={46}
            onClick={() => setColorScheme(id)}
            aria-label={colorScheme === id ? title + ', выбрана' : title}
            leftSection={<OptionIcon size={19} aria-hidden="true" />}
            rightSection={colorScheme === id && <IconCheck size={18} aria-hidden="true" />}
          >
            {title}
          </Menu.Item>
        ))}
      </Menu.Dropdown>
    </Menu>
  );
}

const navigation = [
  { to: '/limits', label: 'Лимиты', icon: IconStack2 },
  { to: '/', label: 'Анализ', icon: IconScan },
  { to: '/profile', label: 'Профиль', icon: IconUserCircle },
];

function Navigation({ filled }: { filled: boolean }) {
  return (
    <nav aria-label="Основные разделы" className={styles.nav}>
      {navigation.map(({ to, label, icon }) => {
        const hasProfile = to === '/profile' && filled;
        const Icon = hasProfile ? IconUserCheck : icon;
        return (
          <NavLink
            key={to}
            to={to}
            end
            className={styles.navLink}
            aria-label={hasProfile ? 'Профиль заполнен' : undefined}
          >
            <Icon size={22} stroke={1.7} aria-hidden="true" />
            <span>{label}</span>
          </NavLink>
        );
      })}
    </nav>
  );
}

export function AppLayout() {
  useProfileSync();
  const { data: profile, signedIn, provider } = useProfile();
  const opened = useRef(false);
  useEffect(() => {
    if (provider && !opened.current) {
      opened.current = true;
      record({ kind: 'app_opened' });
    }
  }, [provider]);
  const { pathname } = useLocation();
  const last = useRef(pathname);
  useLayoutEffect(() => {
    const title =
      !signedIn && (pathname === '/profile' || pathname === '/limits')
        ? 'Вход'
        : (navigation.find((item) => item.to === pathname)?.label ?? 'Страница не найдена');
    document.title = title + ' — ПоСоставу';
    if (last.current !== pathname) {
      const main = document.getElementById('main-content');
      main?.scrollTo(0, 0);
      main?.focus({ preventScroll: true });
      last.current = pathname;
    }
  }, [pathname, signedIn]);
  return (
    <AppShell
      offsetScrollbars={false}
      header={{ height: 'auto', offset: false }}
      footer={{ height: 'auto', offset: false }}
      padding={{ base: 16, xs: 24, sm: 32, md: 40 }}
      classNames={{
        root: styles.shell,
        main: styles.main,
        header: styles.header,
        footer: styles.footer,
      }}
    >
      <a href="#main-content" className={styles.skipLink}>
        Перейти к содержимому
      </a>
      <AppShell.Header>
        <div className={styles.toolbar}>
          <Anchor component={Link} to="/" className={styles.brand} underline="never" c="inherit">
            <img src="/logo.png" alt="" width="34" height="34" />
            <Text component="span" size="lg" fw={750}>
              ПоСоставу
            </Text>
          </Anchor>
          <div className={styles.desktop}>
            <Navigation filled={signedIn && !!profile} />
          </div>
          <Group wrap="nowrap" gap="xs" justify="flex-end">
            <ThemeMenu />
            <InstallAppButton />
          </Group>
        </div>
      </AppShell.Header>
      <AppShell.Main id="main-content" tabIndex={-1}>
        <Stack className={styles.content} gap="lg">
          <PwaStatus />
          <Outlet />
        </Stack>
      </AppShell.Main>
      <AppShell.Footer>
        <Navigation filled={signedIn && !!profile} />
      </AppShell.Footer>
    </AppShell>
  );
}
