// Injected only by admin_web/server.mjs so the preserved landing build gains an
// Admin Login entry point without modifying development/landing source files.
(() => {
  const marker = 'data-vs-admin-link';
  const desktopClass =
    'hidden items-center gap-1.5 rounded-full px-2.5 py-2 text-[0.82rem] font-medium text-brand-brown transition-colors duration-200 hover:bg-brand-espresso/5 hover:text-brand-espresso focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-espresso focus-visible:ring-offset-4 focus-visible:ring-offset-brand-cream lg:inline-flex xl:px-3.5';
  const mobileClass =
    'mt-3 flex items-center gap-2 rounded-2xl px-3 py-3.5 text-base font-medium text-brand-brown transition-colors hover:bg-brand-espresso/5 hover:text-brand-espresso';

  function makeLink(className) {
    const link = document.createElement('a');
    link.href = '/admin/login';
    link.title = 'Admin Login';
    link.setAttribute('aria-label', 'Admin Login — open the VendorSaathi admin dashboard');
    link.setAttribute(marker, '');
    link.className = className;
    link.textContent = 'Admin Login';
    return link;
  }

  const primaryNav = document.querySelector('header nav[aria-label="Primary"]');
  if (primaryNav && !document.querySelector(`[${marker}]`)) {
    primaryNav.insertAdjacentElement('afterend', makeLink(desktopClass));
  }

  function addMobileLink() {
    const mobileNav = document.getElementById('mobile-navigation');
    if (!mobileNav || mobileNav.querySelector(`[${marker}]`)) return;
    mobileNav.appendChild(makeLink(mobileClass));
  }

  document.addEventListener('click', (event) => {
    if (event.target.closest('button[aria-controls="mobile-navigation"]')) {
      requestAnimationFrame(addMobileLink);
    }
  });
})();
