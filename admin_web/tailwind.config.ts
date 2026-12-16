import type { Config } from 'tailwindcss';

export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        brand: {
          yellow: '#F4B400',
          'yellow-dark': '#DCA000',
          soft: '#FEF4CD',
          cream: '#FFFCEF',
          white: '#FFFFFF',
          espresso: '#38200F',
          brown: '#806B55',
          border: '#EAE1D1',
        },
        success: {
          DEFAULT: '#2F7D4F',
          soft: '#EAF6EE',
        },
      },
      fontFamily: {
        sans: [
          'Poppins',
          'Noto Sans Kannada',
          'ui-sans-serif',
          'system-ui',
          '-apple-system',
          'Segoe UI',
          'sans-serif',
        ],
        kannada: ['Noto Sans Kannada', 'Poppins', 'sans-serif'],
      },
      boxShadow: {
        card: '0 1px 2px rgba(56, 32, 15, 0.04), 0 18px 44px -28px rgba(56, 32, 15, 0.32)',
        lift: '0 22px 55px -26px rgba(56, 32, 15, 0.4)',
        nav: '0 1px 0 rgba(56, 32, 15, 0.06), 0 12px 32px -26px rgba(56, 32, 15, 0.3)',
      },
      borderRadius: {
        '4xl': '2rem',
      },
      maxWidth: {
        '8xl': '88rem',
      },
    },
  },
  plugins: [],
} satisfies Config;
