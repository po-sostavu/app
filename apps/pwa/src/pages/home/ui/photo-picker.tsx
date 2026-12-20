import { useCallback, useEffect, useRef, useState } from 'react';
import type { ChangeEvent } from 'react';

import {
  Alert,
  Button,
  Group,
  Loader,
  Modal,
  Stack,
  Text,
  Title,
  UnstyledButton,
} from '@mantine/core';
import { IconCamera, IconPhoto, IconTrash, IconZoomIn } from '@tabler/icons-react';

import type { LabelFrame, LabelPhoto } from '@/features/check';

import { record } from '@/shared/analytics';

import { PhotoError, acceptedTypes } from '../model/photo';
import { preparePhoto } from '../model/prepare';
import { Camera } from './camera';
import { LabelGuide } from './label-guide';
import styles from './photo-picker.module.css';

type Props = {
  photo: LabelPhoto | null;
  onChange: (value: LabelPhoto | null) => void;
  disabled?: boolean;
  onPreparing?: (busy: boolean) => void;
};

function Preview({ photo }: { photo: LabelFrame }) {
  const [zoom, setZoom] = useState(false);
  const image = useCallback(
    (element: HTMLImageElement | null) => {
      if (!element) return;
      const src = URL.createObjectURL(photo.blob);
      element.src = src;
      return () => URL.revokeObjectURL(src);
    },
    [photo],
  );
  return (
    <>
      <UnstyledButton
        className={styles.preview}
        onClick={() => setZoom(true)}
        aria-label="Увеличить фото этикетки"
      >
        <img ref={image} alt="Выбранная этикетка шампуня" />
        <span>
          <IconZoomIn size={20} aria-hidden="true" />
          Увеличить
        </span>
      </UnstyledButton>
      <Modal
        opened={zoom}
        onClose={() => setZoom(false)}
        title="Проверьте, что состав читается"
        closeButtonProps={{ 'aria-label': 'Закрыть фото' }}
        size="xl"
        centered
      >
        <div
          className={styles.zoom}
          tabIndex={0}
          role="region"
          aria-label="Прокрутите, чтобы рассмотреть детали"
        >
          <img ref={image} alt="Этикетка в полном размере" />
        </div>
      </Modal>
    </>
  );
}

export function PhotoPicker({ photo, onChange, disabled = false, onPreparing }: Props) {
  const file = useRef<HTMLInputElement>(null);
  const capture = useRef<HTMLInputElement>(null);
  const version = useRef(0);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState('');
  const [camera, setCamera] = useState(false);
  const busy = pending || disabled;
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
    if (next && !busy) void choose(preparePhoto(next));
  }
  function openCamera() {
    if (window.matchMedia('(pointer: coarse)').matches || !navigator.mediaDevices?.getUserMedia)
      capture.current?.click();
    else setCamera(true);
  }
  return (
    <Stack
      gap="md"
      onDragOver={(e) => e.preventDefault()}
      onDrop={(e) => {
        e.preventDefault();
        const next = e.dataTransfer.files[0];
        if (next && !busy) void choose(preparePhoto(next));
      }}
    >
      <input
        hidden
        ref={file}
        type="file"
        accept={acceptedTypes.join(',')}
        onChange={picked}
        disabled={busy}
      />
      <input
        hidden
        ref={capture}
        type="file"
        accept="image/*"
        capture="environment"
        onChange={picked}
        disabled={busy}
      />
      {camera && (
        <Camera onClose={() => setCamera(false)} onPhoto={(value) => void choose(value)} />
      )}
      {photo ? (
        <Preview photo={photo.upload} />
      ) : (
        <div className={styles.art}>
          <LabelGuide />
        </div>
      )}
      <Stack gap={4}>
        <Title order={2} className={styles.subtitle}>
          {photo ? 'Весь состав видно?' : 'Сфотографируйте состав'}
        </Title>
        <Text c="dimmed" size="sm">
          {photo
            ? 'Если текст размыт или обрезан, замените снимок.'
            : 'Держите камеру ровно. Снимите весь список без бликов.'}
        </Text>
      </Stack>
      {pending && (
        <Group role="status">
          <Loader size="sm" />
          Готовим фото…
        </Group>
      )}
      {error && (
        <Alert color="orange" role="alert">
          {error}
        </Alert>
      )}
      <div className={styles.actions}>
        <Button
          variant={photo ? 'default' : 'filled'}
          radius="md"
          leftSection={<IconCamera size={20} />}
          onClick={openCamera}
          disabled={busy}
        >
          {photo ? 'Переснять' : 'Сделать фото'}
        </Button>
        <Button
          variant="default"
          radius="md"
          leftSection={<IconPhoto size={20} />}
          onClick={() => file.current?.click()}
          disabled={busy}
        >
          {photo ? 'Заменить' : 'Выбрать файл'}
        </Button>
      </div>
      {photo ? (
        <Group justify="space-between" gap="xs">
          <Text size="sm" c="dimmed">
            {photo.upload.width} × {photo.upload.height} ·{' '}
            {Math.ceil(photo.upload.blob.size / 1024)} КБ
          </Text>
          <Button
            color="red"
            variant="subtle"
            size="sm"
            disabled={busy}
            leftSection={<IconTrash size={18} />}
            onClick={() => {
              setError('');
              onChange(null);
            }}
          >
            Удалить
          </Button>
        </Group>
      ) : (
        <Text size="sm" c="dimmed" ta="center">
          JPEG, PNG или WebP до 12 МБ
        </Text>
      )}
    </Stack>
  );
}
