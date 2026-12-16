import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import {
  TAP_TO_READ_RATE_KEY,
  TAP_TO_READ_STORAGE_KEY,
  useTapToRead,
} from '../src/accessibility/useTapToRead';
import type { Locale } from '../src/localization/translations';

interface SpokenUtterance {
  text: string;
  lang: string;
  rate: number;
}

function installSpeechSynthesis() {
  const spoken: SpokenUtterance[] = [];
  const cancel = vi.fn();
  class FakeUtterance {
    lang = '';
    rate = 1;
    constructor(public text: string) {}
  }
  const speak = vi.fn((utterance: FakeUtterance) => {
    spoken.push({ text: utterance.text, lang: utterance.lang, rate: utterance.rate });
  });
  Object.defineProperty(window, 'speechSynthesis', {
    configurable: true,
    writable: true,
    value: { cancel, speak },
  });
  Object.defineProperty(window, 'SpeechSynthesisUtterance', {
    configurable: true,
    writable: true,
    value: FakeUtterance,
  });
  return { spoken, cancel, speak };
}

function Probe({ locale = 'en' }: { locale?: Locale }) {
  const controller = useTapToRead(locale);
  return (
    <div>
      <span data-testid="enabled">{String(controller.enabled)}</span>
      <span data-testid="available">{String(controller.available)}</span>
      <span data-testid="rate">{controller.rate}</span>
      <button type="button" data-testid="toggle" onClick={() => controller.setEnabled(!controller.enabled)}>
        toggle
      </button>
      <button type="button" data-testid="stop" onClick={() => controller.stop()}>
        stop
      </button>
      <button
        type="button"
        data-testid="set-rate"
        onClick={() => controller.setRate(1.5)}
      >
        rate
      </button>
      <div onClick={(event) => controller.announceFromEvent(event.target)}>
        <button type="button" data-testid="target">
          Open orders
        </button>
        <button type="button" data-testid="disabled" disabled>
          Disabled action
        </button>
        <div data-sensitive="true">
          <button type="button" data-testid="sensitive">
            Secret token
          </button>
        </div>
        <input data-testid="password" type="password" aria-label="Password" />
      </div>
    </div>
  );
}

describe('admin Tap-to-Read', () => {
  let speech: ReturnType<typeof installSpeechSynthesis>;

  beforeEach(() => {
    speech = installSpeechSynthesis();
  });

  afterEach(() => {
    delete (window as unknown as { speechSynthesis?: unknown }).speechSynthesis;
    delete (window as unknown as { SpeechSynthesisUtterance?: unknown })
      .SpeechSynthesisUtterance;
  });

  it('is off by default and never speaks before opt-in', async () => {
    const user = userEvent.setup();
    render(<Probe />);

    expect(screen.getByTestId('enabled')).toHaveTextContent('false');
    expect(screen.getByTestId('available')).toHaveTextContent('true');
    expect(window.localStorage.getItem(TAP_TO_READ_STORAGE_KEY)).toBe('false');

    await user.click(screen.getByTestId('target'));
    expect(speech.spoken).toEqual([]);
  });

  it('announces the activated control after opt-in without blocking the click', async () => {
    const user = userEvent.setup();
    render(<Probe />);

    await user.click(screen.getByTestId('toggle'));
    expect(window.localStorage.getItem(TAP_TO_READ_STORAGE_KEY)).toBe('true');

    await user.click(screen.getByTestId('target'));
    expect(speech.spoken).toEqual([
      { text: 'Open orders', lang: 'en-IN', rate: 1 },
    ]);
  });

  it('uses the selected locale and applied speech rate', async () => {
    window.localStorage.setItem(TAP_TO_READ_STORAGE_KEY, 'true');
    const user = userEvent.setup();
    const { unmount } = render(<Probe />);

    await user.click(screen.getByTestId('set-rate'));
    expect(window.localStorage.getItem(TAP_TO_READ_RATE_KEY)).toBe('1.5');
    await user.click(screen.getByTestId('target'));
    expect(speech.spoken).toEqual([
      { text: 'Open orders', lang: 'en-IN', rate: 1.5 },
    ]);
    unmount();

    speech.spoken.length = 0;
    render(<Probe locale="kn" />);
    await user.click(screen.getByTestId('target'));
    expect(speech.spoken).toEqual([
      { text: 'Open orders', lang: 'kn-IN', rate: 1.5 },
    ]);
  });

  it('excludes sensitive and disabled controls', async () => {
    window.localStorage.setItem(TAP_TO_READ_STORAGE_KEY, 'true');
    const user = userEvent.setup();
    render(<Probe />);

    await user.click(screen.getByTestId('sensitive'));
    expect(speech.spoken).toEqual([]);

    await user.click(screen.getByTestId('disabled'));
    expect(speech.spoken).toEqual([]);

    await user.click(screen.getByTestId('target'));
    expect(speech.spoken).toHaveLength(1);
  });

  it('stops speech on demand', async () => {
    window.localStorage.setItem(TAP_TO_READ_STORAGE_KEY, 'true');
    const user = userEvent.setup();
    render(<Probe />);

    await user.click(screen.getByTestId('stop'));
    expect(speech.cancel).toHaveBeenCalledTimes(1);
  });

  it('clamps out-of-range persisted rates', async () => {
    window.localStorage.setItem(TAP_TO_READ_RATE_KEY, '9');
    render(<Probe />);
    expect(screen.getByTestId('rate')).toHaveTextContent('1');
  });
});
