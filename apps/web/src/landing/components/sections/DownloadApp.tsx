import { QRCodeSVG } from 'qrcode.react';
import {
  ArrowRight,
  Download,
  Smartphone,
  Store,
} from 'lucide-react';

import {
  hasCustomerAppDownload,
  hasVendorAppDownload,
  siteConfig,
} from '../../lib/config';
import { Button } from '../ui/Button';
import { PhoneFrame } from '../ui/PhoneFrame';
import { Reveal } from '../ui/Reveal';
import { SectionHeading } from '../ui/SectionHeading';

const CUSTOMER_ORANGE = '#F97316';
const VENDOR_GREEN = '#16A34A';

export function DownloadApp() {
  const customerReleaseMeta = `Version ${siteConfig.customerAppVersion} · ${siteConfig.customerApkSize} · Android 7.0+`;
  const vendorReleaseMeta = `Version ${siteConfig.vendorAppVersion} · ${siteConfig.vendorApkSize} · Android 7.0+`;

  const customerDownloadUrl = siteConfig.customerAppDownloadUrl;
  const vendorDownloadUrl = siteConfig.vendorAppDownloadUrl;

  // For QR codes, we need absolute URLs. Use siteOrigin if available, otherwise relative.
  const getAbsoluteUrl = (relativeUrl: string) => {
    if (siteConfig.siteOrigin) {
      return `${siteConfig.siteOrigin}${relativeUrl}`;
    }
    return new URL(relativeUrl, window.location.origin).href;
  };

  return (
    <section
      id="download"
      aria-labelledby="download-title"
      className="pb-20 sm:pb-24 lg:pb-28"
    >
      <div className="container-page">
        <Reveal>
          <SectionHeading
            eyebrow="Get the apps"
            title="Two apps. One local marketplace."
            titleId="download-title"
            align="center"
            description="Choose the experience built for you — whether you're shopping from nearby stores or running your own business."
          />
        </Reveal>

        <div className="mt-12 grid gap-8 lg:grid-cols-2">
          {/* Customer App Card */}
          <Reveal delay={0.06} y={20}>
            <article
              className="relative overflow-hidden rounded-[2rem] border border-brand-border bg-brand-white p-6 sm:p-8 shadow-card transition-all duration-300 hover:shadow-lift hover:-translate-y-1"
              style={{ borderColor: `${CUSTOMER_ORANGE}33` }}
            >
              <div
                aria-hidden="true"
                className="absolute top-0 left-0 right-0 h-1"
                style={{ background: `linear-gradient(90deg, ${CUSTOMER_ORANGE}, ${CUSTOMER_ORANGE}CC)` }}
              />

              <div className="flex items-start gap-4">
                <div
                  className="flex-shrink-0 grid h-14 w-14 place-items-center rounded-xl"
                  style={{ background: `${CUSTOMER_ORANGE}15` }}
                >
                  <Smartphone className="h-7 w-7" style={{ color: CUSTOMER_ORANGE }} aria-hidden="true" />
                </div>
                <div className="flex-1 min-w-0">
                  <h3 className="text-lg font-semibold text-brand-espresso">Customer App</h3>
                  <p className="mt-1 text-sm text-brand-brown">
                    Shop nearby stores, track deliveries, earn rewards.
                  </p>
                </div>
              </div>

              <div className="mt-6 relative mx-auto w-full max-w-[300px]">
                <PhoneFrame
                  src="/screenshots/customer-home.webp"
                  alt="VendorSaathi Customer App home screen showing nearby vendors"
                  className="ring-1 border-[#F97316]/20"
                />
              </div>

              <div className="mt-6 space-y-3 text-sm text-brand-brown">
                <div className="flex items-center gap-2">
                  <span className="h-1.5 w-1.5 rounded-full" style={{ background: CUSTOMER_ORANGE }} aria-hidden="true" />
                  <span>Discover nearby vendors on map & list</span>
                </div>
                <div className="flex items-center gap-2">
                  <span className="h-1.5 w-1.5 rounded-full" style={{ background: CUSTOMER_ORANGE }} aria-hidden="true" />
                  <span>Browse products with Kannada support</span>
                </div>
                <div className="flex items-center gap-2">
                  <span className="h-1.5 w-1.5 rounded-full" style={{ background: CUSTOMER_ORANGE }} aria-hidden="true" />
                  <span>Single-vendor cart & flexible checkout</span>
                </div>
                <div className="flex items-center gap-2">
                  <span className="h-1.5 w-1.5 rounded-full" style={{ background: CUSTOMER_ORANGE }} aria-hidden="true" />
                  <span>Live GPS delivery tracking</span>
                </div>
                <div className="flex items-center gap-2">
                  <span className="h-1.5 w-1.5 rounded-full" style={{ background: CUSTOMER_ORANGE }} aria-hidden="true" />
                  <span>Loyalty rewards & saved addresses</span>
                </div>
              </div>

              {hasCustomerAppDownload ? (
                <div className="mt-7 flex flex-col gap-4 sm:flex-row sm:items-center">
                  <Button
                    href={customerDownloadUrl}
                    download
                    variant="dark"
                    size="lg"
                    icon={<Download className="h-[18px] w-[18px]" />}
                    iconRight={<ArrowRight className="h-[18px] w-[18px]" />}
                    ariaLabel="Download VendorSaathi Customer App for Android"
                    className="w-full sm:w-auto bg-[#F97316] border-[#F97316] hover:bg-[#ea640f] hover:border-[#ea640f]"
                  >
                    Download Customer App
                  </Button>
                  <p className="text-[0.72rem] font-medium text-brand-espresso/65">
                    {customerReleaseMeta}
                  </p>
                </div>
              ) : (
                <div className="mt-7">
                  <Button
                    disabled
                    variant="dark"
                    size="lg"
                    icon={<Download className="h-[18px] w-[18px]" />}
                    iconRight={<ArrowRight className="h-[18px] w-[18px]" />}
                    ariaLabel="Customer app download not configured"
                    className="w-full sm:w-auto bg-[#F97316] border-[#F97316]"
                  >
                    Download Customer App
                  </Button>
                  <p className="mt-2 text-[0.72rem] font-medium text-brand-espresso/65">
                    {customerReleaseMeta}
                  </p>
                </div>
              )}

              <div className="mt-5 flex items-center gap-3 rounded-2xl border border-brand-espresso/10 bg-brand-cream p-3">
                <div className="rounded-xl bg-brand-white p-1.5">
                  <QRCodeSVG
                    value={getAbsoluteUrl(customerDownloadUrl)}
                    size={86}
                    bgColor="#FFFFFF"
                    fgColor="#38200F"
                    level="M"
                    role="img"
                    aria-label="QR code for the VendorSaathi Customer App download"
                  />
                </div>
                <p className="max-w-[140px] text-[0.72rem] font-medium leading-snug text-brand-espresso/70">
                  Scan to download the Customer App on your Android phone.
                </p>
              </div>
            </article>
          </Reveal>

          {/* Vendor App Card */}
          <Reveal delay={0.12} y={20}>
            <article
              className="relative overflow-hidden rounded-[2rem] border border-brand-border bg-brand-white p-6 sm:p-8 shadow-card transition-all duration-300 hover:shadow-lift hover:-translate-y-1"
              style={{ borderColor: `${VENDOR_GREEN}33` }}
            >
              <div
                aria-hidden="true"
                className="absolute top-0 left-0 right-0 h-1"
                style={{ background: `linear-gradient(90deg, ${VENDOR_GREEN}, ${VENDOR_GREEN}CC)` }}
              />

              <div className="flex items-start gap-4">
                <div
                  className="flex-shrink-0 grid h-14 w-14 place-items-center rounded-xl"
                  style={{ background: `${VENDOR_GREEN}15` }}
                >
                  <Store className="h-7 w-7" style={{ color: VENDOR_GREEN }} aria-hidden="true" />
                </div>
                <div className="flex-1 min-w-0">
                  <h3 className="text-lg font-semibold text-brand-espresso">Vendor App</h3>
                  <p className="mt-1 text-sm text-brand-brown">
                    Manage your storefront, orders, inventory & payments.
                  </p>
                </div>
              </div>

              <div className="mt-6 relative mx-auto w-full max-w-[300px]">
                <PhoneFrame
                  src="/screenshots/vendor-dashboard.webp"
                  alt="VendorSaathi Vendor App dashboard showing sales analytics"
                  className="ring-1 border-[#16A34A]/20"
                />
              </div>

              <div className="mt-6 space-y-3 text-sm text-brand-brown">
                <div className="flex items-center gap-2">
                  <span className="h-1.5 w-1.5 rounded-full" style={{ background: VENDOR_GREEN }} aria-hidden="true" />
                  <span>Dashboard with sales analytics & forecasts</span>
                </div>
                <div className="flex items-center gap-2">
                  <span className="h-1.5 w-1.5 rounded-full" style={{ background: VENDOR_GREEN }} aria-hidden="true" />
                  <span>Order queue with status timeline</span>
                </div>
                <div className="flex items-center gap-2">
                  <span className="h-1.5 w-1.5 rounded-full" style={{ background: VENDOR_GREEN }} aria-hidden="true" />
                  <span>Product catalogue & inventory management</span>
                </div>
                <div className="flex items-center gap-2">
                  <span className="h-1.5 w-1.5 rounded-full" style={{ background: VENDOR_GREEN }} aria-hidden="true" />
                  <span>Payments tracking & udhaar ledger</span>
                </div>
                <div className="flex items-center gap-2">
                  <span className="h-1.5 w-1.5 rounded-full" style={{ background: VENDOR_GREEN }} aria-hidden="true" />
                  <span>Delivery Agent mode included</span>
                </div>
              </div>

              {hasVendorAppDownload ? (
                <div className="mt-7 flex flex-col gap-4 sm:flex-row sm:items-center">
                  <Button
                    href={vendorDownloadUrl}
                    download
                    variant="dark"
                    size="lg"
                    icon={<Download className="h-[18px] w-[18px]" />}
                    iconRight={<ArrowRight className="h-[18px] w-[18px]" />}
                    ariaLabel="Download VendorSaathi Vendor App for Android"
                    className="w-full sm:w-auto bg-[#16A34A] border-[#16A34A] hover:bg-[#15823b] hover:border-[#15823b]"
                  >
                    Download Vendor App
                  </Button>
                  <p className="text-[0.72rem] font-medium text-brand-espresso/65">
                    {vendorReleaseMeta}
                  </p>
                </div>
              ) : (
                <div className="mt-7">
                  <Button
                    disabled
                    variant="dark"
                    size="lg"
                    icon={<Download className="h-[18px] w-[18px]" />}
                    iconRight={<ArrowRight className="h-[18px] w-[18px]" />}
                    ariaLabel="Vendor app download not configured"
                    className="w-full sm:w-auto bg-[#16A34A] border-[#16A34A]"
                  >
                    Download Vendor App
                  </Button>
                  <p className="mt-2 text-[0.72rem] font-medium text-brand-espresso/65">
                    {vendorReleaseMeta}
                  </p>
                </div>
              )}

              <div className="mt-5 flex items-center gap-3 rounded-2xl border border-brand-espresso/10 bg-brand-cream p-3">
                <div className="rounded-xl bg-brand-white p-1.5">
                  <QRCodeSVG
                    value={getAbsoluteUrl(vendorDownloadUrl)}
                    size={86}
                    bgColor="#FFFFFF"
                    fgColor="#38200F"
                    level="M"
                    role="img"
                    aria-label="QR code for the VendorSaathi Vendor App download"
                  />
                </div>
                <p className="max-w-[140px] text-[0.72rem] font-medium leading-snug text-brand-espresso/70">
                  Scan to download the Vendor App on your Android phone.
                </p>
              </div>
            </article>
          </Reveal>
        </div>

        <Reveal delay={0.18} className="mt-10 text-center">
          <p className="text-sm text-brand-brown">
            Both apps require Android 7.0 (API 24) or higher.
            {' '}
            <span className="font-medium text-brand-espresso">Release builds, signed with production keystores.</span>
          </p>
        </Reveal>
      </div>
    </section>
  );
}
