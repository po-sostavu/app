import { useCallback } from 'react';

export function usePhotoSource(blob: Blob) {
  return useCallback(
    (element: HTMLImageElement | null) => {
      if (!element) return;
      const src = URL.createObjectURL(blob);
      element.src = src;
      return () => URL.revokeObjectURL(src);
    },
    [blob],
  );
}
