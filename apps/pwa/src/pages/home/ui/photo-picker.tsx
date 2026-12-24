import { useEffect, useRef, useState } from 'react';
import type { ChangeEvent } from 'react';

import { ActionIcon, Alert, Button, Group, Loader, Menu, Stack, Text, Title } from '@mantine/core';
import { IconCamera, IconChevronDown, IconCrop, IconPhoto, IconTrash } from '@tabler/icons-react';

import type { LabelPhoto } from '@/features/check';

import { record } from '@/shared/analytics';

import { PhotoError, acceptedTypes } from '../model/photo';
import { preparePhoto } from '../model/prepare';
import { Camera } from './camera';
import { CropDialog } from './crop-dialog';
import { LabelGuide } from './label-guide';
import styles from './photo-picker.module.css';
import { PhotoViewer } from './photo-viewer';

type Props = {
  photo: LabelPhoto | null;
  onChange: (value: LabelPhoto | null) => void;
  onPreparing?: (busy: boolean) => void;
};

function CropButton({
  photo,
  onChange,
  disabled,
}: {
  photo: LabelPhoto;
  onChange: Props['onChange'];
  disabled: boolean;
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button
        variant="subtle"
        leftSection={<IconCrop size={18} aria-hidden="true" />}
        aria-haspopup="dialog"
        disabled={disabled}
        onClick={() => setOpen(true)}
      >
        Обрезать
      </Button>
      <CropDialog
        opened={open && !disabled}
        photo={photo}
        onClose={() => setOpen(false)}
        onApply={onChange}
      />
    </>
  );
}

export function PhotoPicker({ photo, onChange, onPreparing }: Props) {
  const file = useRef<HTMLInputElement>(null);
  const capture = useRef<HTMLInputElement>(null);
  const version = useRef(0);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState('');
  const [camera, setCamera] = useState(false);
  useEffect(
    () => () => {
      version.current++;
    },
    [],
  );
  async function choose(next: Promise<LabelPhoto>) {
    const turn = ++version.current;
    setError('');
    setPending(true);
    onPreparing?.(true);
    try {
      const value = await next;
      if (turn === version.current) onChange(value);
    } catch (reason) {
      if (turn !== version.current) return;
      setError(
        reason instanceof PhotoError
          ? reason.message
          : 'Не удалось открыть фото. Возможно, файл повреждён. Выберите другой снимок.',
      );
      record({ kind: 'request_failed', reason: 'invalid_file' });
    } finally {
      if (turn === version.current) {
        setPending(false);
        onPreparing?.(false);
      }
    }
  }
  function picked(event: ChangeEvent<HTMLInputElement>) {
    const next = event.target.files?.[0];
    event.target.value = '';
    if (next && !pending) void choose(preparePhoto(next));
  }
  function openCamera() {
    if (window.matchMedia('(pointer: coarse)').matches || !navigator.mediaDevices?.getUserMedia)
      capture.current?.click();
    else setCamera(true);
  }
  return (
    <Stack
      gap={photo ? 'sm' : 'md'}
      className={styles.picker}
      onDragOver={(e) => e.preventDefault()}
      onDrop={(e) => {
        e.preventDefault();
        const next = e.dataTransfer.files[0];
        if (next && !pending) void choose(preparePhoto(next));
      }}
    >
      <input
        hidden
        ref={file}
        type="file"
        accept={acceptedTypes.join(',')}
        onChange={picked}
        disabled={pending}
      />
      <input
        hidden
        ref={capture}
        type="file"
        accept="image/*"
        capture="environment"
        onChange={picked}
        disabled={pending}
      />
      <Camera
        opened={camera}
        onClose={() => setCamera(false)}
        onPhoto={(value) => void choose(value)}
      />
      {photo ? (
        <>
          <Title order={1} className={styles.title}>
            Весь состав видно?
          </Title>
          <PhotoViewer frame={photo.upload} />
          <div className={styles.actions}>
            <CropButton
              photo={photo}
              onChange={(next) => {
                setError('');
                onChange(next);
              }}
              disabled={pending}
            />
            <Menu position="bottom" radius="md" shadow="sm" returnFocus>
              <Menu.Target>
                <Button
                  variant="subtle"
                  disabled={pending}
                  rightSection={<IconChevronDown size={16} aria-hidden="true" />}
                >
                  Заменить
                </Button>
              </Menu.Target>
              <Menu.Dropdown>
                <Menu.Item
                  mih={46}
                  leftSection={<IconCamera size={19} aria-hidden="true" />}
                  onClick={openCamera}
                >
                  Переснять
                </Menu.Item>
                <Menu.Item
                  mih={46}
                  leftSection={<IconPhoto size={19} aria-hidden="true" />}
                  onClick={() => file.current?.click()}
                >
                  Выбрать файл
                </Menu.Item>
              </Menu.Dropdown>
            </Menu>
            <ActionIcon
              size={44}
              variant="subtle"
              color="red"
              aria-label="Удалить"
              title="Удалить фото"
              disabled={pending}
              onClick={() => {
                setError('');
                onChange(null);
              }}
            >
              <IconTrash size={20} aria-hidden="true" />
            </ActionIcon>
          </div>
        </>
      ) : (
        <>
          <div className={styles.art}>
            <LabelGuide />
          </div>
          <Stack gap="xs" align="center">
            <Title order={1} className={styles.title}>
              Проверка шампуня
            </Title>
            <Text c="dimmed" ta="center" className={styles.subtitle}>
              Сфотографируйте весь список ингредиентов без бликов
            </Text>
          </Stack>
          <Stack gap="sm">
            <Button
              leftSection={<IconCamera size={21} aria-hidden="true" />}
              onClick={openCamera}
              disabled={pending}
            >
              Сделать фото
            </Button>
            <Button
              variant="default"
              leftSection={<IconPhoto size={21} aria-hidden="true" />}
              onClick={() => file.current?.click()}
              disabled={pending}
            >
              Выбрать файл
            </Button>
          </Stack>
        </>
      )}
      {pending && (
        <Group role="status" justify="center" gap="sm">
          <Loader size="sm" />
          Готовим фото…
        </Group>
      )}
      {error && (
        <Alert color="orange" role="alert">
          {error}
        </Alert>
      )}
    </Stack>
  );
}
