import { GithubOutlined } from '@ant-design/icons';
import { BookOpenIcon, DownloadIcon, MessageCircleQuestionIcon, WaypointsIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { ALLMYSTUFF_URL, REPOSITORY_URL, SUPPORT_URL } from '@/lib/product.ts';

export const Community = () => {
  const { t } = useTranslation();

  const communities = [
    {
      name: 'Hardware guide',
      icon: <BookOpenIcon size={24} />,
      url: 'https://wiki.sipeed.com/nanokvmgo'
    },
    {
      name: 'GitHub',
      icon: <GithubOutlined style={{ fontSize: '20px' }} width={24} height={24} />,
      url: REPOSITORY_URL
    },
    {
      name: 'AllMyStuff',
      icon: <WaypointsIcon size={24} />,
      url: ALLMYSTUFF_URL
    },
    {
      name: 'CEC Support',
      icon: <DownloadIcon size={24} />,
      url: SUPPORT_URL
    },
    {
      name: 'FAQ',
      icon: <MessageCircleQuestionIcon size={24} />,
      url: 'https://wiki.sipeed.com/hardware/en/kvm/NanoKVM_Go/faq.html'
    }
  ];

  return (
    <>
      <div className="text-neutral-400">{t('settings.about.community')}</div>

      <div className="mt-5 flex flex-wrap gap-3">
        {communities.map((community) => (
          <a
            key={community.name}
            className="flex h-[64px] w-[80px] flex-col items-center justify-center space-y-2 rounded-lg text-neutral-300 outline outline-1 outline-neutral-800 hover:bg-neutral-800 hover:text-white focus:bg-neutral-800 md:h-[72px] md:w-[100px]"
            href={community.url}
            target="_blank"
            rel="noreferrer"
          >
            {community.icon}
            <span className="text-center text-xs">{community.name}</span>
          </a>
        ))}
      </div>
    </>
  );
};
