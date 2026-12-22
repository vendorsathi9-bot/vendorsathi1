import { Reveal } from '../ui/Reveal';
import { SectionHeading } from '../ui/SectionHeading';
import { FEATURES } from '../../content/site';

export function Features() {
  return (
    <section
      id="features"
      aria-labelledby="features-title"
      className="relative border-y border-brand-border/70 bg-brand-soft/45 py-20 sm:py-24 lg:py-28"
    >
      <div className="container-page">
        <Reveal>
          <SectionHeading
            eyebrow="Platform features"
            title="Built for how local commerce actually works."
            titleId="features-title"
            align="center"
            className="mx-auto"
            description="Every feature exists because a vendor, customer, or delivery partner needed it — not because it looked good on a roadmap."
          />
        </Reveal>

        <div className="relative mt-14 grid gap-6 md:grid-cols-2 lg:grid-cols-4">
          <div
            aria-hidden="true"
            className="absolute left-[12%] right-[12%] top-[56px] hidden border-t border-dashed border-brand-espresso/15 md:block"
          />

          {FEATURES.map((feature, index) => {
            const Icon = feature.icon;
            return (
              <Reveal key={feature.title} delay={index * 0.06} y={16}>
                <article className="group relative flex h-full flex-col rounded-3xl border border-brand-border bg-brand-white p-6 shadow-card transition-all duration-300 hover:-translate-y-1 hover:border-brand-yellow/70 hover:shadow-lift sm:p-7">
                  <div className="flex items-start justify-between">
                    <span className="grid h-12 w-12 place-items-center rounded-2xl bg-brand-soft text-brand-espresso transition-colors duration-300 group-hover:bg-brand-yellow">
                      <Icon className="h-[22px] w-[22px]" aria-hidden="true" />
                    </span>
                    <span
                      aria-hidden="true"
                      className="text-4xl font-semibold tracking-[-0.05em] text-brand-espresso/10"
                    >
                      0{index + 1}
                    </span>
                  </div>

                  <h3 className="mt-6 text-lg font-semibold tracking-[-0.02em] text-brand-espresso">
                    {feature.title}
                  </h3>
                  <p className="mt-2.5 text-sm leading-relaxed text-brand-brown">
                    {feature.description}
                  </p>
                </article>
              </Reveal>
            );
          })}
        </div>
      </div>
    </section>
  );
}
