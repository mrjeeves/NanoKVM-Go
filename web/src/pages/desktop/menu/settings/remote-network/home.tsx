import { Divider } from 'antd';
import { useSetAtom } from 'jotai';
import { useTranslation } from 'react-i18next';

import { ButtonBase } from '@/components/ui/button-base.tsx';
import { settingTabAtom } from '@/jotai/settings.ts';
import { PRODUCT_LOGO } from '@/lib/product.ts';

import { RemoteNetworkComponentCard } from './component-card.tsx';
import type { RemoteNetworkComponent } from './types.ts';

type RemoteNetworkHomeProps = {
  components: readonly RemoteNetworkComponent[];
  onOpen: (id: string) => void;
};

/** Home page of the remote network section: one card per registered component. */
export const RemoteNetworkHome = ({ components, onOpen }: RemoteNetworkHomeProps) => {
  const { t } = useTranslation();
  const setSettingTab = useSetAtom(settingTabAtom);

  return (
    <>
      <div className="flex items-center justify-between">
        <span className="text-base font-bold">{t('settings.remoteNetwork.title')}</span>
      </div>
      <Divider className="opacity-50" />

      <div className="h-10" />

      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <ButtonBase
          className="flex min-h-20 w-full items-center gap-3 rounded-lg border border-neutral-700 px-4 py-3 text-left enabled:hover:bg-neutral-800 sm:col-span-2"
          onClick={() => setSettingTab('mesh')}
        >
          <img className="size-7 shrink-0 object-contain" src={PRODUCT_LOGO} alt="" />
          <span className="flex flex-col gap-1">
            <span className="font-semibold text-neutral-100">{t('settings.mesh.title')}</span>
            <span className="text-xs text-neutral-400">{t('settings.mesh.launcherDescription')}</span>
          </span>
        </ButtonBase>
        {components.map((component) => (
          <RemoteNetworkComponentCard key={component.id} component={component} onOpen={onOpen} />
        ))}
      </div>
    </>
  );
};
