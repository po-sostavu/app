import { Anchor, Text } from '@mantine/core';
import { IconChevronRight, IconUserCircle } from '@tabler/icons-react';
import { Link } from 'react-router';

import { budgetLabel, useProfile } from '@/entities/profile';

import styles from './home-page.module.css';

export function ProfileLink() {
  const { data: profile, isPending, isError } = useProfile();
  return (
    <Anchor component={Link} to="/profile" className={styles.profile} underline="never">
      <IconUserCircle size={26} stroke={1.6} aria-hidden="true" />
      <div>
        <Text fw={740}>
          {isPending
            ? 'Открываем профиль…'
            : isError
              ? 'Проверить профиль'
              : profile
                ? 'Ваши предпочтения'
                : 'Заполните профиль'}
        </Text>
        <Text size="sm" c="dimmed" lineClamp={2} mt={3}>
          {profile
            ? profile.preferences
            : isError
              ? 'Не удалось прочитать данные браузера. Откройте профиль и повторите попытку.'
              : 'Расскажите, какой шампунь вы ищете, и выберите ценовые категории.'}
        </Text>
        {profile && (
          <Text size="sm" mt={4} fw={700}>
            {budgetLabel(profile.budget)}
          </Text>
        )}
      </div>
      <IconChevronRight size={20} aria-hidden="true" />
    </Anchor>
  );
}
