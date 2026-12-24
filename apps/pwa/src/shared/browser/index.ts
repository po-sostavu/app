export const standaloneDisplay = window.matchMedia(
  '(display-mode: standalone), (display-mode: minimal-ui), (display-mode: window-controls-overlay)',
);

export function isIosStandalone() {
  return 'standalone' in navigator && navigator.standalone === true;
}
