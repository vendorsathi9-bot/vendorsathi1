export function BrandLogo({ className = 'h-12 w-12' }: { className?: string }) {
  return <img src="/assets/branding/weblogo.webp" alt="VendorSaathi" width={48} height={48} decoding="async" className={`block shrink-0 object-contain ${className}`} />;
}
