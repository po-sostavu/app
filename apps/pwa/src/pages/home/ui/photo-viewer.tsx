import { useLayoutEffect, useRef, useState } from 'react';

import { ActionIcon, Anchor, Modal, UnstyledButton } from '@mantine/core';
import { useElementSize, useMergedRef } from '@mantine/hooks';
import { IconMinus, IconPlus, IconZoomIn } from '@tabler/icons-react';

import type { LabelFrame } from '@/features/check';

import { usePhotoSource } from '../model/use-photo-source';
import styles from './photo-viewer.module.css';

function FullPhoto({ frame }: { frame: LabelFrame }) {
  const image = usePhotoSource(frame.blob);
  const { ref: measure, width, height } = useElementSize<HTMLDivElement>();
  const ref = useRef<HTMLDivElement>(null);
  const viewport = useMergedRef(measure, ref);
  const [zoom, setZoom] = useState(1);
  const center = useRef({ x: 0.5, y: 0.5 });
  const fit = Math.min(width / frame.width, height / frame.height);
  const size = Math.max(1, Math.floor(frame.width * fit * zoom));

  function scale(next: number) {
    const box = ref.current;
    if (!box) return;
    center.current = {
      x: (box.scrollLeft + box.clientWidth / 2) / box.scrollWidth,
      y: (box.scrollTop + box.clientHeight / 2) / box.scrollHeight,
    };
    setZoom(next);
  }
  useLayoutEffect(() => {
    const box = ref.current;
    if (!box) return;
    box.scrollLeft = box.scrollWidth * center.current.x - box.clientWidth / 2;
    box.scrollTop = box.scrollHeight * center.current.y - box.clientHeight / 2;
  }, [size]);

  return (
    <>
      <div
        ref={viewport}
        className={styles.viewport}
        role="region"
        aria-label="Просмотр этикетки"
        tabIndex={0}
      >
        <img ref={image} alt="Этикетка в полном размере" width={size} draggable={false} />
      </div>
      <div className={styles.tools}>
        <ActionIcon
          size={46}
          radius="xl"
          variant="light"
          aria-label="Уменьшить"
          disabled={zoom === 1}
          onClick={() => scale(zoom / 2)}
        >
          <IconMinus aria-hidden="true" size={20} />
        </ActionIcon>
        <span className={styles.scale} aria-live="polite">
          {zoom}×
        </span>
        <ActionIcon
          size={46}
          radius="xl"
          variant="light"
          aria-label="Увеличить"
          disabled={zoom === 8}
          onClick={() => scale(zoom * 2)}
        >
          <IconPlus aria-hidden="true" size={20} />
        </ActionIcon>
      </div>
    </>
  );
}

const resultLabel = 'Проанализированная фотография';

export function PhotoViewer({
  frame,
  original = false,
}: {
  frame: LabelFrame;
  original?: boolean;
}) {
  const [open, setOpen] = useState(false);
  const image = usePhotoSource(frame.blob);
  return (
    <>
      {original ? (
        <Anchor
          component="button"
          type="button"
          className={styles.original}
          c="var(--app-blue)"
          fw={600}
          size="sm"
          aria-haspopup="dialog"
          aria-label={resultLabel}
          onClick={() => setOpen(true)}
        >
          <img ref={image} alt="Исходное фото этикетки" />
          <span>{resultLabel}</span>
          <IconZoomIn size={18} aria-hidden="true" />
        </Anchor>
      ) : (
        <UnstyledButton
          className={styles.preview}
          onClick={() => setOpen(true)}
          aria-label="Увеличить фото этикетки"
          aria-haspopup="dialog"
        >
          <img ref={image} alt="Выбранная этикетка шампуня" />
          <span>
            <IconZoomIn size={20} aria-hidden="true" />
          </span>
        </UnstyledButton>
      )}
      <Modal
        opened={open}
        onClose={() => setOpen(false)}
        title={original ? 'Исходное фото' : 'Проверьте, что состав читается'}
        closeButtonProps={{ 'aria-label': 'Закрыть фото' }}
        classNames={{
          content: styles.viewer,
          header: styles.header,
          body: styles.body,
          close: styles.close,
        }}
        fullScreen
      >
        <FullPhoto frame={frame} />
      </Modal>
    </>
  );
}
