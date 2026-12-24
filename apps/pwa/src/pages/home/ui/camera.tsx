import { useEffect, useRef, useState } from 'react';

import { Button, Modal, Notification, Stack, Text } from '@mantine/core';
import { IconCamera } from '@tabler/icons-react';

import type { LabelPhoto } from '@/features/check';

import { capturePhoto } from '../model/prepare';
import styles from './photo-picker.module.css';

type Props = {
  opened: boolean;
  onClose: () => void;
  onPhoto: (p: Promise<LabelPhoto>) => void;
};

export function Camera(props: Props) {
  return (
    <Modal
      opened={props.opened}
      title="Снимите состав целиком"
      onClose={props.onClose}
      centered
      closeButtonProps={{ 'aria-label': 'Закрыть камеру' }}
    >
      <CameraPreview {...props} />
    </Modal>
  );
}

function CameraPreview({ opened, onClose, onPhoto }: Props) {
  const ref = useRef<HTMLVideoElement>(null);
  const [state, setState] = useState<'asking' | 'ready' | 'failed'>('asking');
  useEffect(() => {
    if (!opened) return;
    let stopped = false;
    let stream: MediaStream | undefined;
    const stop = () => stream?.getTracks().forEach((track) => track.stop());
    const timer = window.setTimeout(() => {
      stopped = true;
      stop();
      setState('failed');
    }, 25000);
    void navigator.mediaDevices
      .getUserMedia({
        video: {
          facingMode: { ideal: 'environment' },
          width: { ideal: 1920 },
          height: { ideal: 1080 },
        },
        audio: false,
      })
      .then(async (value) => {
        stream = value;
        const video = ref.current;
        if (stopped || !video) {
          stop();
          return;
        }
        video.srcObject = value;
        await video.play();
        if (!stopped) setState('ready');
      })
      .catch(() => {
        stop();
        if (!stopped) setState('failed');
      })
      .finally(() => clearTimeout(timer));
    return () => {
      stopped = true;
      clearTimeout(timer);
      stop();
    };
  }, [opened]);

  return (
    <Stack>
      {state === 'asking' && <Text role="status">Ждём доступа к камере…</Text>}
      {state === 'failed' ? (
        <Notification withCloseButton={false} color="orange" title="Камера недоступна">
          Закройте это окно и выберите готовый снимок из файлов.
        </Notification>
      ) : (
        <>
          <video
            ref={ref}
            muted
            playsInline
            className={styles.camera}
            aria-label="Изображение с камеры"
          />
          <Button
            disabled={!opened || state !== 'ready'}
            leftSection={<IconCamera size={20} />}
            onClick={() => {
              const video = ref.current;
              if (!video || !video.videoWidth) return;
              onPhoto(capturePhoto(video));
              onClose();
            }}
          >
            Снять
          </Button>
        </>
      )}
      <Button variant="default" onClick={onClose}>
        Отмена
      </Button>
    </Stack>
  );
}
