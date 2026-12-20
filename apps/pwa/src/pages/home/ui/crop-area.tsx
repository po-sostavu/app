import { useId, useRef, useState } from 'react';
import type { KeyboardEvent, PointerEvent } from 'react';

import { VisuallyHidden } from '@mantine/core';
import { useElementSize } from '@mantine/hooks';

import type { LabelFrame } from '@/features/check';

import type { ImageRegion } from '@/shared/image';

import { adjust } from '../model/crop';
import type { Handle } from '../model/crop';
import { usePhotoSource } from '../model/use-photo-source';
import styles from './crop-area.module.css';

type Props = {
  source: LabelFrame;
  box: ImageRegion;
  disabled: boolean;
  valid: boolean;
  onChange: (next: ImageRegion) => void;
  onReady: (image: HTMLImageElement) => void;
  onError: () => void;
};

const handles = [
  ['nw', 'Верхний левый угол'],
  ['ne', 'Верхний правый угол'],
  ['sw', 'Нижний левый угол'],
  ['se', 'Нижний правый угол'],
] as const;
const arrows = {
  ArrowUp: [0, -1],
  ArrowDown: [0, 1],
  ArrowLeft: [-1, 0],
  ArrowRight: [1, 0],
} as const;

type Drag = {
  id: number;
  handle: Handle;
  box: ImageRegion;
  x: number;
  y: number;
  rect: DOMRect;
  moved: boolean;
};

export function CropArea({ source, box, valid, disabled, onChange, onReady, onError }: Props) {
  const hint = useId();
  const picture = useRef<HTMLDivElement>(null);
  const image = usePhotoSource(source.blob);
  const drag = useRef<Drag | null>(null);
  const [picked, setPicked] = useState<Handle | null>(null);
  const { ref, width, height } = useElementSize<HTMLDivElement>();
  const scale = Math.min(width / source.width, height / source.height);
  const style = {
    left: box.x * scale,
    top: box.y * scale,
    width: box.width * scale,
    height: box.height * scale,
  };

  function start(e: PointerEvent<HTMLButtonElement>, handle: Handle) {
    if (disabled || !e.isPrimary || e.button !== 0 || !picture.current) return;
    const rect = picture.current.getBoundingClientRect();
    if (!rect.width || !rect.height) return;
    e.currentTarget.setPointerCapture(e.pointerId);
    drag.current = { id: e.pointerId, handle, box, x: e.clientX, y: e.clientY, rect, moved: false };
  }

  function update(e: PointerEvent<HTMLButtonElement>) {
    const d = drag.current;
    if (!d || d.id !== e.pointerId || disabled) return;
    const dx = e.clientX - d.x;
    const dy = e.clientY - d.y;
    if (!d.moved && Math.hypot(dx, dy) < 3) return;
    d.moved = true;
    setPicked(null);
    onChange(
      adjust(
        source,
        d.box,
        d.handle,
        (dx * source.width) / d.rect.width,
        (dy * source.height) / d.rect.height,
      ),
    );
  }

  function finish(e: PointerEvent<HTMLButtonElement>) {
    const d = drag.current;
    if (!d || d.id !== e.pointerId || disabled) return;
    update(e);
    drag.current = null;
    if (d.moved) return;
    // Two taps let a guest reposition a corner without holding it down.
    if (picked === d.handle) {
      setPicked(null);
      return;
    }
    if (!picked && d.handle !== 'move') {
      setPicked(d.handle);
      return;
    }
    const x = ((e.clientX - d.rect.left) * source.width) / d.rect.width;
    const y = ((e.clientY - d.rect.top) * source.height) / d.rect.height;
    const handle = picked ?? 'move';
    const offsetX = handle === 'move' ? 0.5 : Number(handle.endsWith('e'));
    const offsetY = handle === 'move' ? 0.5 : Number(handle.startsWith('s'));
    setPicked(null);
    onChange(
      adjust(
        source,
        box,
        handle,
        x - box.x - box.width * offsetX,
        y - box.y - box.height * offsetY,
      ),
    );
  }

  function keyboard(e: KeyboardEvent<HTMLButtonElement>, handle: Handle) {
    if (disabled || !Object.hasOwn(arrows, e.key)) return;
    e.preventDefault();
    const [x, y] = arrows[e.key as keyof typeof arrows];
    const step = e.altKey
      ? 1
      : Math.max(1, Math.round(Math.min(source.width, source.height) * (e.shiftKey ? 0.05 : 0.01)));
    setPicked(null);
    onChange(adjust(source, box, handle, x * step, y * step));
  }

  const controls = {
    disabled,
    'aria-describedby': hint,
    onPointerMove: update,
    onPointerUp: finish,
    onPointerCancel: () => {
      drag.current = null;
    },
  };

  return (
    <div className={styles.stage}>
      <div className={styles.view} ref={ref}>
        <div
          ref={picture}
          className={styles.picture}
          style={{ width: source.width * scale, height: source.height * scale }}
        >
          <img
            ref={image}
            alt="Исходник для обрезки"
            draggable={false}
            onLoad={(e) => onReady(e.currentTarget)}
            onError={onError}
          />
          <div className={styles.mask} aria-hidden="true">
            <div className={styles.selection} style={style} />
          </div>
          <button
            type="button"
            className={styles.move}
            aria-label="Переместить рамку"
            {...controls}
            onPointerDown={(e) => start(e, 'move')}
            onKeyDown={(e) => keyboard(e, 'move')}
          />
          <div
            className={styles.corners}
            style={style}
            onBlur={(e) => {
              if (e.relatedTarget && !picture.current?.contains(e.relatedTarget)) setPicked(null);
            }}
          >
            {handles.map(([handle, name]) => (
              <button
                key={handle}
                type="button"
                className={styles.corner}
                data-corner={handle}
                aria-label={name}
                aria-pressed={picked === handle}
                onClick={(e) => {
                  if (e.detail === 0) setPicked(picked === handle ? null : handle);
                }}
                {...controls}
                onPointerDown={(e) => start(e, handle)}
                onKeyDown={(e) => keyboard(e, handle)}
              />
            ))}
          </div>
        </div>
      </div>
      <span className={styles.hint} id={hint} role="status">
        <span aria-hidden="true" className={styles.space}>
          Передвиньте рамку или потяните за угол
        </span>
        <span className={valid || picked ? undefined : styles.warning}>
          {picked
            ? 'Нажмите, куда передвинуть угол'
            : valid
              ? 'Передвиньте рамку или потяните за угол'
              : 'Расширьте рамку для чтения текста'}
        </span>
        <VisuallyHidden>
          Стрелки перемещают рамку или угол. Удерживайте Shift для большого шага или Alt для одного
          пикселя.
        </VisuallyHidden>
      </span>
      <VisuallyHidden aria-live="polite">
        Слева {box.x}, сверху {box.y}. Размер {box.width} на {box.height} пикселей.
      </VisuallyHidden>
    </div>
  );
}
