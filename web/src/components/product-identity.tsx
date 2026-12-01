import { PRODUCT_LOGO, PRODUCT_NAME } from '@/lib/product.ts';

export function ProductIdentity({ compact = false }: { compact?: boolean }) {
  if (compact) {
    return (
      <span className="flex items-center gap-2 text-base font-semibold text-neutral-100">
        <img src={PRODUCT_LOGO} className="size-6 object-contain" alt="" />
        {PRODUCT_NAME}
      </span>
    );
  }

  return (
    <div className="flex flex-col items-center gap-3 text-neutral-100">
      <img src={PRODUCT_LOGO} className="size-16 object-contain" alt="" />
      <h1 className="text-xl font-semibold">{PRODUCT_NAME}</h1>
    </div>
  );
}
