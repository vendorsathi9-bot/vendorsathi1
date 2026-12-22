import { Languages } from 'lucide-react';

import { CUSTOMER_FEATURES } from '../../content/site';
import { PhoneFrame } from '../ui/PhoneFrame';
import { Reveal } from '../ui/Reveal';
import { SectionHeading } from '../ui/SectionHeading';

export function CustomerExperience() {
  return (
    <section
      id="customers"
      aria-labelledby="customers-title"
      className="relative overflow-hidden border-y border-brand-border/70 bg-brand-soft/40 py-20 sm:py-24 lg:py-28"
    >
      <div className="container-page">
        <div className="grid items-start gap-14 lg:grid-cols-[1.1fr_0.9fr] lg:gap-16">
          <div>
            <Reveal>
              <SectionHeading
                eyebrow="Customer App"
                title="A calmer way to shop nearby."
                titleId="customers-title"
                description="From discovering open shops to tracking your delivery live — every step is designed to feel clear, local, and familiar."
              />
            </Reveal>

            <ul className="mt-8 space-y-5" role="list">
              {CUSTOMER_FEATURES.map((item, index) => {
                const Icon = item.icon;
                return (
                  <Reveal
                    key={item.title}
                    as="li"
                    delay={index * 0.04}
                    y={14}
                    className="flex gap-3.5"
                  >
                    <span className="mt-0.5 grid h-10 w-10 shrink-0 place-items-center rounded-xl border border-brand-border bg-brand-white text-brand-espresso">
                      <Icon className="h-5 w-5" aria-hidden="true" />
                    </span>
                    <div>
                      <h3 className="text-sm font-semibold text-brand-espresso">
                        {item.title}
                      </h3>
                      <p className="mt-0.5 text-sm leading-relaxed text-brand-brown">
                        {item.description}
                      </p>
                    </div>
                  </Reveal>
                );
              })}
            </ul>

            <Reveal delay={0.2} className="mt-8">
              <a
                href="#download"
                className="inline-flex items-center gap-2 rounded-full border border-brand-border bg-brand-white px-4 py-2 text-xs font-medium text-brand-brown shadow-sm hover:shadow-md transition-shadow"
              >
                <Languages
                  className="h-4 w-4 text-brand-espresso"
                  aria-hidden="true"
                />
                Available in English and{' '}
                <span className="font-kannada">ಕನ್ನಡ</span>
              </a>
            </Reveal>
          </div>

          <Reveal delay={0.12} className="relative">
            <div
              aria-hidden="true"
              className="absolute inset-x-8 bottom-10 top-12 rounded-[3rem] bg-brand-yellow/15"
            />
            <div
              aria-hidden="true"
              className="dot-grid absolute -right-2 top-0 h-24 w-24 opacity-40"
            />

            <div className="relative mx-auto flex max-w-[520px] items-start gap-4 sm:gap-5">
              <figure className="w-[53%] shrink-0">
                <PhoneFrame
                  src="/screenshots/customer-home.webp"
                  alt="VendorSaathi Customer App home screen showing nearby vendors on map and list"
                  className="transition-transform duration-300 hover:-translate-y-1"
                />
                <figcaption className="mt-3 text-center text-[0.7rem] font-medium text-brand-brown">
                  Discover nearby vendors
                </figcaption>
              </figure>

              <figure className="mt-10 w-[44%] shrink-0 sm:mt-12">
                <PhoneFrame
                  src="/screenshots/customer-tracking.webp"
                  alt="VendorSaathi Customer App order tracking with live GPS"
                  className="transition-transform duration-300 hover:-translate-y-1"
                />
                <figcaption className="mt-3 text-center text-[0.7rem] font-medium text-brand-brown">
                  Live delivery tracking
                </figcaption>
              </figure>
            </div>

            <div className="relative mt-7 flex justify-center">
              <a
                href="#download"
                className="inline-flex items-center gap-2 rounded-full border border-brand-border bg-brand-white px-4 py-2 text-xs font-medium text-brand-brown shadow-sm hover:shadow-md transition-shadow"
              >
                <Languages
                  className="h-4 w-4 text-brand-espresso"
                  aria-hidden="true"
                />
                Available in English and{' '}
                <span className="font-kannada">ಕನ್ನಡ</span>
              </a>
            </div>
          </Reveal>
        </div>
      </div>
    </section>
  );
}
