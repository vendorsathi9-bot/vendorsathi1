import { useLocale } from '../../localization/LocaleProvider';
import type { TranslationKey } from '../../localization/translations';

export function ModulePage({ titleKey }: { titleKey: TranslationKey }) {
  const { t } = useLocale();

  return (
    <section className="card-surface p-8" aria-labelledby="module-placeholder-title">
      <p className="text-xs font-semibold uppercase tracking-[0.2em] text-brand-brown">
        {t('placeholder.requested')}
      </p>
      <h2 id="module-placeholder-title" className="mt-3 text-2xl font-semibold text-brand-espresso">
        {t(titleKey)}
      </h2>
      <p className="mt-4 max-w-2xl text-sm leading-7 text-brand-brown">{t('placeholder.title')}</p>
      <p className="mt-2 max-w-2xl text-sm leading-7 text-brand-brown">{t('placeholder.body')}</p>
      <div className="mt-6 inline-flex rounded-full bg-brand-soft px-4 py-2 text-sm font-medium text-brand-espresso">
        {t('app.comingSoon')}
      </div>
    </section>
  );
}
