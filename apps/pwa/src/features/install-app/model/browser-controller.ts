import { isIosStandalone, standaloneDisplay } from '@/shared/browser';

import { createInstallController } from './install-controller';

const browserNavigator = navigator as Navigator & {
  getInstalledRelatedApps?: () => Promise<{ platform: string; url?: string; id?: string }[]>;
};

export const installController = createInstallController({
  events: window,
  displayMode: standaloneDisplay,
  isStandalone: isIosStandalone,
  origin: window.location.origin,
  getInstalledRelatedApps: browserNavigator.getInstalledRelatedApps?.bind(browserNavigator),
});

if (import.meta.hot) {
  import.meta.hot.dispose(() => installController.dispose());
}
