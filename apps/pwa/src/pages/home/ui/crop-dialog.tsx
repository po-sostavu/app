import { useEffect, useRef, useState } from 'react';

import { Button, Modal, Notification } from '@mantine/core';
import { IconRestore } from '@tabler/icons-react';

import type { LabelPhoto } from '@/features/check';

import { fullFrame, sameFrame, usable } from '../model/crop';
import { PhotoError } from '../model/photo';
import { cropPhoto } from '../model/prepare';
import { CropArea } from './crop-area';
import styles from './crop-dialog.module.css';
import viewer from './photo-viewer.module.css';

type Props = {
  opened: boolean;
  photo: LabelPhoto;
  onClose: () => void;
  onApply: (next: LabelPhoto) => void;
};

export function CropDialog(props: Props) {
  return (
    <Modal
      opened={props.opened}
      fullScreen
      title="Обрезать фото"
      onClose={props.onClose}
      closeButtonProps={{ 'aria-label': 'Отменить обрезку' }}
      classNames={{
        content: viewer.viewer,
        header: viewer.header,
        body: viewer.body,
        close: viewer.close,
      }}
    >
      <CropEditor {...props} />
    </Modal>
  );
}

function CropEditor({ opened, photo, onClose, onApply }: Props) {
  const full = fullFrame(photo.original);
  const [box, setBox] = useState(photo.crop ?? full);
  const [error, setError] = useState('');
  const [pending, setPending] = useState(false);
  const [image, setImage] = useState<HTMLImageElement | null>(null);
  const turn = useRef(0);
  const valid = usable(photo.original, box);
  useEffect(
    () => () => {
      turn.current++;
    },
    [opened],
  );

  async function apply() {
    if (!opened || !image || !valid || pending) return;
    const id = ++turn.current;
    setPending(true);
    try {
      const result = await cropPhoto(photo, box, image);
      if (turn.current !== id) return;
      if (result !== photo) onApply(result);
      onClose();
    } catch (reason) {
      if (turn.current !== id) return;
      setError(
        reason instanceof PhotoError
          ? reason.message
          : 'Не удалось подготовить фрагмент. Попробуйте ещё раз.',
      );
      setPending(false);
    }
  }

  return (
    <>
      <CropArea
        source={photo.original}
        box={box}
        valid={valid}
        disabled={pending}
        onChange={(next) => {
          setBox(next);
          setError('');
        }}
        onReady={setImage}
        onError={() => setError('Не удалось открыть оригинал. Выберите другое фото.')}
      />
      <div className={styles.footer}>
        {error && (
          <Notification color="red" mb="sm" withCloseButton={false}>
            {error}
          </Notification>
        )}
        <div className={styles.tools}>
          <Button
            variant="subtle"
            disabled={pending || sameFrame(box, full)}
            leftSection={<IconRestore size={18} aria-hidden="true" />}
            onClick={() => {
              setBox(full);
              setError('');
            }}
          >
            Сбросить
          </Button>
          <Button disabled={!image || !valid} loading={pending} onClick={() => void apply()}>
            Готово
          </Button>
        </div>
      </div>
    </>
  );
}
