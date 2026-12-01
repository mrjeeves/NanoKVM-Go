import { Divider } from 'antd';
import { PRODUCT_LOGO, PRODUCT_NAME } from '@/lib/product.ts';

import { Community } from './community.tsx';
import { Hostname } from './hostname.tsx';
import { Information } from './information.tsx';

export const About = () => {
  return (
    <>
      <div className="flex items-center gap-3">
        <img className="size-8 object-contain" src={PRODUCT_LOGO} alt="" />
        <div className="text-base font-bold">{PRODUCT_NAME}</div>
      </div>
      <Divider className="opacity-50" />

      <Information />
      <Hostname />
      <Divider className="opacity-50" />

      <Community />
    </>
  );
};
