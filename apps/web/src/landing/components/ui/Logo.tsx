import { cn } from '../../lib/cn';

interface LogoProps {
  tone?: 'dark' | 'light';
  className?: string;
  markClassName?: string;
  wordmarkClassName?: string;
}

export function Logo({
  tone = 'dark',
  className,
  markClassName,
  wordmarkClassName,
}: LogoProps) {
  return (
    <span className={cn('inline-flex items-center gap-2.5', className)}>
      <span
        className={cn(
          'grid h-10 w-10 shrink-0 place-items-center rounded-[13px] bg-brand-yellow shadow-[inset_0_-2px_0_rgba(56,32,15,0.16)]',
          markClassName,
        )}
      >
        <img src="/assets/branding/weblogo.webp" alt="" width={22} height={22} decoding="async" className="h-[22px] w-[22px] object-contain" />
      </span>
      <span
        className={cn(
          'text-[1.16rem] font-semibold leading-none tracking-[-0.035em]',
          tone === 'light' ? 'text-brand-cream' : 'text-brand-espresso',
          wordmarkClassName,
        )}
      >
        VendorSaathi
      </span>
    </span>
  );
}
