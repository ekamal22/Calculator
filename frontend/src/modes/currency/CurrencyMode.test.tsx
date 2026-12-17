import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  createCurrencyApi,
  type ConvertRequest,
  type ConvertResponse,
  type CurrenciesResponse,
  type CurrencyApi,
} from '../../api/currency';
import { ApiError, createHttpClient } from '../../api/http';
import { ServicesContext } from '../../api/services';
import { contractFetch, forState, loadFixture } from '../../test/contract';
import { expectNoAxeViolations, fakeServices, renderWithServices } from '../../test/render';
import CurrencyMode from './CurrencyMode';
import { PAIR_KEY } from './pair';

const SOURCE = 'European Central Bank via Frankfurter';

const LIST: CurrenciesResponse = {
  currencies: [
    { code: 'EUR', name: 'Euro' },
    { code: 'GBP', name: 'British Pound' },
    { code: 'JPY', name: 'Japanese Yen' },
    { code: 'USD', name: 'United States Dollar' },
  ],
  rateDate: '2026-12-16',
  stale: false,
  source: SOURCE,
};

function answer(request: ConvertRequest, over: Partial<ConvertResponse> = {}): ConvertResponse {
  return {
    amount: request.amount,
    from: request.from,
    to: request.to,
    rate: '0.93423',
    result: request.amount === '250' ? '233.56' : '1.00',
    rateDate: '2026-12-16',
    fetchedAt: '2026-12-17T09:14:03Z',
    stale: false,
    source: SOURCE,
    ...over,
  };
}

interface Deferred<T> {
  promise: Promise<T>;
  resolve: (value: T) => void;
  reject: (error: unknown) => void;
}

function deferred<T>(): Deferred<T> {
  let resolve!: (value: T) => void;
  let reject!: (error: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

interface SetupOptions {
  convert?: CurrencyApi['convert'];
  currencies?: CurrencyApi['currencies'];
  active?: boolean;
}

function setup(options: SetupOptions = {}) {
  const currencies = vi.fn(options.currencies ?? (() => Promise.resolve(LIST)));
  const convert = vi.fn(options.convert ?? ((request) => Promise.resolve(answer(request))));
  const services = fakeServices({ currency: { currencies, convert } });
  const utils = renderWithServices(<CurrencyMode active={options.active ?? true} />, services);
  const setActive = (active: boolean) => {
    utils.rerender(
      <ServicesContext.Provider value={services}>
        <CurrencyMode active={active} />
      </ServicesContext.Provider>,
    );
  };
  return { currencies, convert, setActive, ...utils };
}

const amountField = () => screen.getByRole('textbox', { name: 'Amount' });
const fromSelect = () => screen.getByRole('combobox', { name: 'From' });
const toSelect = () => screen.getByRole('combobox', { name: 'To' });
const panel = () => screen.getByRole('group', { name: 'Converted amount' });

/** Waits until the currency list has loaded and the selects are usable. */
async function listLoaded() {
  await waitFor(() => {
    expect(fromSelect()).toBeEnabled();
  });
}

async function typeAmount(text: string) {
  await userEvent.clear(amountField());
  await userEvent.type(amountField(), text);
}

beforeEach(() => {
  window.localStorage.clear();
});

describe('Currency mode: loading and the form', () => {
  it('shows a loading state, then the currencies with the default pair', async () => {
    const list = deferred<CurrenciesResponse>();
    setup({ currencies: () => list.promise });
    expect(fromSelect()).toBeDisabled();
    expect(toSelect()).toBeDisabled();
    expect(panel()).toHaveTextContent('Loading currencies');

    await act(async () => {
      list.resolve(LIST);
      await list.promise;
    });
    await listLoaded();
    expect(fromSelect()).toHaveValue('USD');
    expect(toSelect()).toHaveValue('EUR');
    expect(within(fromSelect()).getAllByRole('option')).toHaveLength(4);
    expect(
      within(fromSelect()).getByRole('option', { name: 'USD - United States Dollar' }),
    ).toBeInTheDocument();
    expect(panel()).toHaveTextContent('Enter an amount to convert');
  });

  it('loads the list once', async () => {
    const { currencies } = setup();
    await listLoaded();
    await typeAmount('250');
    await screen.findByText('233.56 EUR');
    expect(currencies).toHaveBeenCalledTimes(1);
  });

  it('states the data source and says the rates are not real-time', () => {
    setup();
    const link = screen.getByRole('link', { name: 'Frankfurter' });
    expect(link).toHaveAttribute('href', 'https://frankfurter.dev');
    expect(link).toHaveAttribute('rel', expect.stringContaining('noopener'));
    expect(screen.getByRole('contentinfo')).toHaveTextContent('European Central Bank');
    expect(screen.getByRole('contentinfo')).toHaveTextContent('Not real-time or tradable quotes');
  });

  it('labels every control', async () => {
    setup();
    await listLoaded();
    expect(screen.getByLabelText('Amount')).toBe(amountField());
    expect(screen.getByLabelText('From')).toBe(fromSelect());
    expect(screen.getByLabelText('To')).toBe(toSelect());
    expect(screen.getByRole('button', { name: 'Swap currencies' })).toBeInTheDocument();
    expect(amountField()).toHaveAttribute('inputmode', 'decimal');
  });
});

describe('Currency mode: converting', () => {
  it('shows the result with the rate, both dates and the source after typing', async () => {
    const { convert } = setup();
    await listLoaded();
    await userEvent.type(amountField(), '250');
    expect(convert).not.toHaveBeenCalled(); // typing waits for the debounce

    expect(await screen.findByText('233.56 EUR')).toBeInTheDocument();
    expect(convert).toHaveBeenCalledTimes(1);
    expect(convert.mock.calls[0]?.[0]).toEqual({ amount: '250', from: 'USD', to: 'EUR' });
    expect(within(panel()).getByText('250 USD =')).toBeInTheDocument();
    expect(within(panel()).getByText('1 USD = 0.93423 EUR')).toBeInTheDocument();
    expect(panel()).toHaveTextContent(
      'ECB reference rates published 2026-12-16. Last retrieved 2026-12-17 09:14 UTC.',
    );
    expect(screen.getByRole('status')).toHaveTextContent(
      '250 USD is 233.56 EUR. Reference rates published 2026-12-16.',
    );
  });

  it('puts thousands separators in what it shows, never in what it sends', async () => {
    const { convert } = setup({
      convert: (request) =>
        Promise.resolve(answer(request, { result: '1234567.50', rate: '1234.5' })),
    });
    await listLoaded();
    await userEvent.type(amountField(), '1000000');
    expect(await screen.findByText('1,234,567.50 EUR')).toBeInTheDocument();
    expect(within(panel()).getByText('1,000,000 USD =')).toBeInTheDocument();
    expect(within(panel()).getByText('1 USD = 1,234.5 EUR')).toBeInTheDocument();
    expect(convert.mock.calls[0]?.[0]).toEqual({ amount: '1000000', from: 'USD', to: 'EUR' });
  });

  it('sends the trimmed amount', async () => {
    const { convert } = setup();
    await listLoaded();
    await userEvent.type(amountField(), '  250 ');
    await screen.findByText('233.56 EUR');
    expect(convert.mock.calls[0]?.[0].amount).toBe('250');
  });

  it('converts at once when the currency changes, and when it is swapped', async () => {
    const { convert } = setup();
    await listLoaded();
    await typeAmount('250');
    await screen.findByText('233.56 EUR');

    await userEvent.selectOptions(toSelect(), 'GBP');
    await waitFor(() => {
      expect(convert).toHaveBeenCalledTimes(2);
    });
    expect(convert.mock.calls[1]?.[0]).toEqual({ amount: '250', from: 'USD', to: 'GBP' });

    await userEvent.click(screen.getByRole('button', { name: 'Swap currencies' }));
    expect(fromSelect()).toHaveValue('GBP');
    expect(toSelect()).toHaveValue('USD');
    await waitFor(() => {
      expect(convert).toHaveBeenCalledTimes(3);
    });
    expect(convert.mock.calls[2]?.[0]).toEqual({ amount: '250', from: 'GBP', to: 'USD' });
  });

  it('converts at once on Enter, without waiting for the debounce', async () => {
    const { convert } = setup();
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await waitFor(() => {
      expect(convert).toHaveBeenCalledTimes(1);
    });
    await screen.findByText('233.56 EUR');
    expect(convert).toHaveBeenCalledTimes(1);
  });

  it('allows the same currency on both sides', async () => {
    const { convert } = setup();
    await listLoaded();
    await userEvent.selectOptions(toSelect(), 'USD');
    await userEvent.type(amountField(), '5{Enter}');
    await waitFor(() => {
      expect(convert).toHaveBeenCalledWith(
        { amount: '5', from: 'USD', to: 'USD' },
        expect.anything(),
      );
    });
  });

  it('cancels the request it supersedes', async () => {
    const first = deferred<ConvertResponse>();
    const { convert } = setup({ convert: () => first.promise });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await waitFor(() => {
      expect(convert).toHaveBeenCalledTimes(1);
    });
    const signal = convert.mock.calls[0]?.[1]?.signal;
    expect(signal?.aborted).toBe(false);
    await userEvent.selectOptions(toSelect(), 'GBP');
    expect(signal?.aborted).toBe(true);
  });
});

describe('Currency mode: validation', () => {
  it('says what is wrong, links it to the field and sends nothing', async () => {
    const { convert } = setup();
    await listLoaded();
    await userEvent.type(amountField(), '12,5');
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Enter a plain number such as 250 or 12.5');
    expect(amountField()).toHaveAttribute('aria-invalid', 'true');
    expect(amountField()).toHaveAttribute('aria-describedby', alert.id);
    await userEvent.keyboard('{Enter}');
    await new Promise((resolve) => setTimeout(resolve, 400));
    expect(convert).not.toHaveBeenCalled();
    expect(panel()).toHaveTextContent('Enter an amount to convert');
  });

  it.each([
    ['-5', 'Amount cannot be negative'],
    ['1234567890123456', 'Use at most 15 digits before the decimal point'],
    ['0.1234567', 'Use at most 6 decimal places'],
  ])('explains %j', async (text, message) => {
    setup();
    await listLoaded();
    await userEvent.type(amountField(), text);
    expect(await screen.findByRole('alert')).toHaveTextContent(message);
  });

  it('is not an error to leave the field empty', async () => {
    const { convert } = setup();
    await listLoaded();
    await userEvent.type(amountField(), '1');
    await userEvent.clear(amountField());
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(amountField()).not.toHaveAttribute('aria-invalid');
    await new Promise((resolve) => setTimeout(resolve, 400));
    expect(convert).not.toHaveBeenCalled();
  });

  it('recovers when the amount is corrected', async () => {
    setup();
    await listLoaded();
    await userEvent.type(amountField(), '25x');
    await screen.findByRole('alert');
    await userEvent.type(amountField(), '{Backspace}0');
    expect(await screen.findByText('233.56 EUR')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('accepts a leading and a trailing decimal point', async () => {
    const { convert } = setup();
    await listLoaded();
    await userEvent.type(amountField(), '.5{Enter}');
    await waitFor(() => {
      expect(convert).toHaveBeenCalledWith(
        { amount: '.5', from: 'USD', to: 'EUR' },
        expect.anything(),
      );
    });
    await userEvent.clear(amountField());
    await userEvent.type(amountField(), '250.{Enter}');
    await waitFor(() => {
      expect(convert).toHaveBeenCalledWith(
        { amount: '250.', from: 'USD', to: 'EUR' },
        expect.anything(),
      );
    });
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
});

describe('Currency mode: a result is never shown under other labels', () => {
  it('keeps the previous result, with its own labels, marked as updating, while a new amount is awaited', async () => {
    const second = deferred<ConvertResponse>();
    let calls = 0;
    setup({
      convert: (request) => (++calls === 1 ? Promise.resolve(answer(request)) : second.promise),
    });
    await listLoaded();
    await typeAmount('250');
    await screen.findByText('233.56 EUR');

    // Editing to a valid new amount (2500) keeps the previous result on screen.
    await userEvent.type(amountField(), '0{Enter}');
    await waitFor(() => {
      expect(panel()).toHaveAttribute('aria-busy', 'true');
    });
    // The field says 2500, the panel still says what it was calculated for.
    expect(amountField()).toHaveValue('2500');
    expect(within(panel()).getByText('250 USD =')).toBeInTheDocument();
    expect(within(panel()).getByText('233.56 EUR')).toBeInTheDocument();
    expect(panel()).not.toHaveTextContent('2,500 USD');
    expect(panel()).toHaveTextContent('Updating. Showing the previous result');
    expect(panel()).toHaveAttribute('data-updating', 'true');

    await act(async () => {
      second.resolve(answer({ amount: '2500', from: 'USD', to: 'EUR' }, { result: '2335.60' }));
      await second.promise;
    });
    expect(await within(panel()).findByText('2,500 USD =')).toBeInTheDocument();
    expect(panel()).toHaveAttribute('aria-busy', 'false');
  });

  it('keeps the previous currencies on the result while new ones are awaited', async () => {
    const second = deferred<ConvertResponse>();
    let calls = 0;
    setup({
      convert: (request) => (++calls === 1 ? Promise.resolve(answer(request)) : second.promise),
    });
    await listLoaded();
    await typeAmount('250');
    await screen.findByText('233.56 EUR');
    await userEvent.selectOptions(toSelect(), 'JPY');
    await waitFor(() => {
      expect(panel()).toHaveAttribute('aria-busy', 'true');
    });
    expect(within(panel()).getByText('233.56 EUR')).toBeInTheDocument(); // not relabelled JPY
    expect(panel()).not.toHaveTextContent('JPY');
  });

  it('clears the result the moment the amount becomes invalid', async () => {
    setup();
    await listLoaded();
    await typeAmount('250');
    await screen.findByText('233.56 EUR');
    await userEvent.type(amountField(), 'x');
    expect(panel()).not.toHaveTextContent('233.56');
    expect(panel()).toHaveTextContent('Enter an amount to convert');
  });

  it('does not announce an intermediate state for every keystroke', async () => {
    setup();
    await listLoaded();
    await typeAmount('250');
    await screen.findByText('233.56 EUR');
    await userEvent.type(amountField(), '0');
    // While the next answer is awaited the earlier announcement is not repeated or replaced.
    expect(screen.getByRole('status')).toHaveTextContent(
      '250 USD is 233.56 EUR. Reference rates published 2026-12-16.',
    );
  });
});

describe('Currency mode: a late answer cannot overwrite a newer one', () => {
  it('ignores the first answer for A when it arrives after the answer for A, B, A', async () => {
    const pending: Deferred<ConvertResponse>[] = [];
    const { convert } = setup({
      convert: () => {
        const next = deferred<ConvertResponse>();
        pending.push(next);
        return next.promise;
      },
    });
    await listLoaded();

    await userEvent.type(amountField(), '250{Enter}'); // A: request 1
    await waitFor(() => {
      expect(convert).toHaveBeenCalledTimes(1);
    });
    await userEvent.clear(amountField());
    await userEvent.type(amountField(), '300{Enter}'); // B: request 2
    await waitFor(() => {
      expect(convert).toHaveBeenCalledTimes(2);
    });
    await userEvent.clear(amountField());
    await userEvent.type(amountField(), '250{Enter}'); // A again: request 3
    await waitFor(() => {
      expect(convert).toHaveBeenCalledTimes(3);
    });

    const [first, second, third] = pending;
    const request = { amount: '250', from: 'USD', to: 'EUR' };
    await act(async () => {
      third?.resolve(answer(request, { rateDate: '2026-12-17', result: '233.99' }));
      await third?.promise;
    });
    expect(await screen.findByText('233.99 EUR')).toBeInTheDocument();

    // The stale answers arrive last, in the worst order.
    await act(async () => {
      first?.resolve(answer(request, { rateDate: '2026-12-15', result: '111.11' }));
      second?.resolve(answer({ ...request, amount: '300' }, { result: '222.22' }));
      await Promise.all([first?.promise, second?.promise]);
    });
    expect(panel()).toHaveTextContent('233.99 EUR');
    expect(panel()).toHaveTextContent('published 2026-12-17');
    expect(panel()).not.toHaveTextContent('111.11');
    expect(panel()).not.toHaveTextContent('222.22');
  });

  it('ignores a late answer after the inputs changed, even for matching text', async () => {
    const pending: Deferred<ConvertResponse>[] = [];
    const { convert } = setup({
      convert: () => {
        const next = deferred<ConvertResponse>();
        pending.push(next);
        return next.promise;
      },
    });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await waitFor(() => {
      expect(convert).toHaveBeenCalledTimes(1);
    });
    await userEvent.selectOptions(toSelect(), 'GBP');
    await userEvent.selectOptions(toSelect(), 'EUR'); // back to the first inputs
    await act(async () => {
      pending[0]?.resolve(answer({ amount: '250', from: 'USD', to: 'EUR' }, { result: '111.11' }));
      await pending[0]?.promise;
    });
    expect(panel()).not.toHaveTextContent('111.11');
  });
});

describe('Currency mode: edits that do not change the request', () => {
  const quiet = () => new Promise((resolve) => setTimeout(resolve, 450));

  it('adding whitespace after a successful conversion sends nothing and keeps the result as it is', async () => {
    const { convert } = setup();
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await screen.findByText('233.56 EUR');
    expect(convert).toHaveBeenCalledTimes(1);

    await userEvent.type(amountField(), ' ');
    expect(amountField()).toHaveValue('250 ');
    await quiet();
    expect(convert).toHaveBeenCalledTimes(1);
    expect(panel()).toHaveAttribute('aria-busy', 'false');
    expect(panel()).not.toHaveAttribute('data-updating', 'true');
    expect(panel()).not.toHaveTextContent('Updating');
    expect(within(panel()).getByText('233.56 EUR')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('whitespace in front of the amount behaves the same', async () => {
    const { convert } = setup();
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await screen.findByText('233.56 EUR');
    await userEvent.click(amountField());
    await userEvent.keyboard('{Home} ');
    expect(amountField()).toHaveValue(' 250');
    await quiet();
    expect(convert).toHaveBeenCalledTimes(1);
    expect(panel()).toHaveAttribute('aria-busy', 'false');
  });

  it('adding whitespace during an in-flight request does not lose its answer or send another', async () => {
    const first = deferred<ConvertResponse>();
    const { convert } = setup({ convert: () => first.promise });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await waitFor(() => {
      expect(convert).toHaveBeenCalledTimes(1);
    });
    const signal = convert.mock.calls[0]?.[1]?.signal;

    await userEvent.type(amountField(), '  ');
    await quiet();
    expect(convert).toHaveBeenCalledTimes(1);
    expect(signal?.aborted).toBe(false); // the legitimate request was not cancelled

    await act(async () => {
      first.resolve(answer({ amount: '250', from: 'USD', to: 'EUR' }));
      await first.promise;
    });
    expect(await screen.findByText('233.56 EUR')).toBeInTheDocument();
    expect(panel()).toHaveAttribute('aria-busy', 'false');
    expect(convert).toHaveBeenCalledTimes(1);
  });

  it('whitespace while the amount is still debouncing neither sends early nor delays it again', async () => {
    const { convert } = setup();
    await listLoaded();
    await userEvent.type(amountField(), '250 ');
    expect(convert).not.toHaveBeenCalled();
    expect(await screen.findByText('233.56 EUR')).toBeInTheDocument();
    expect(convert).toHaveBeenCalledTimes(1);
    expect(convert.mock.calls[0]?.[0].amount).toBe('250');
  });

  it('swapping identical currencies sends nothing and keeps the result', async () => {
    const { convert } = setup();
    await listLoaded();
    await userEvent.selectOptions(toSelect(), 'USD'); // USD to USD
    await userEvent.type(amountField(), '250{Enter}');
    await waitFor(() => {
      expect(convert).toHaveBeenCalledTimes(1);
    });
    await waitFor(() => {
      expect(panel()).toHaveAttribute('aria-busy', 'false');
    });
    const shown = panel().textContent;

    await userEvent.click(screen.getByRole('button', { name: 'Swap currencies' }));
    await quiet();
    expect(convert).toHaveBeenCalledTimes(1);
    expect(panel().textContent).toBe(shown);
    expect(panel()).toHaveAttribute('aria-busy', 'false');
    expect(fromSelect()).toHaveValue('USD');
    expect(toSelect()).toHaveValue('USD');
  });

  it('swapping identical currencies during an in-flight request keeps that request', async () => {
    const first = deferred<ConvertResponse>();
    let calls = 0;
    const { convert } = setup({
      convert: (request) => (++calls === 1 ? Promise.resolve(answer(request)) : first.promise),
    });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await screen.findByText('233.56 EUR');
    await userEvent.selectOptions(toSelect(), 'USD'); // a new request, held open
    await waitFor(() => {
      expect(convert).toHaveBeenCalledTimes(2);
    });
    const signal = convert.mock.calls[1]?.[1]?.signal;

    await userEvent.click(screen.getByRole('button', { name: 'Swap currencies' }));
    await quiet();
    expect(convert).toHaveBeenCalledTimes(2);
    expect(signal?.aborted).toBe(false);

    await act(async () => {
      first.resolve(
        answer({ amount: '250', from: 'USD', to: 'USD' }, { result: '250.00', rate: '1' }),
      );
      await first.promise;
    });
    expect(await screen.findByText('250.00 USD')).toBeInTheDocument();
  });

  it('selecting the currency that is already selected sends nothing', async () => {
    const { convert } = setup();
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await screen.findByText('233.56 EUR');
    await userEvent.selectOptions(fromSelect(), 'USD');
    await userEvent.selectOptions(toSelect(), 'EUR');
    await quiet();
    expect(convert).toHaveBeenCalledTimes(1);
    expect(panel()).toHaveAttribute('aria-busy', 'false');
    expect(within(panel()).getByText('233.56 EUR')).toBeInTheDocument();
  });

  it('a real change right after a no-op is sent and its answer applies', async () => {
    const { convert } = setup();
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await screen.findByText('233.56 EUR');
    await userEvent.type(amountField(), ' '); // no-op
    await userEvent.type(amountField(), '0'); // 250 0 is not a number: invalid, clears
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    await userEvent.clear(amountField());
    await userEvent.type(amountField(), '300{Enter}');
    await waitFor(() => {
      expect(convert).toHaveBeenCalledTimes(2);
    });
    expect(convert.mock.calls[1]?.[0].amount).toBe('300');
  });
});

describe('Currency mode: errors and Retry keep working', () => {
  const quiet = () => new Promise((resolve) => setTimeout(resolve, 450));
  const down = () =>
    new ApiError('RATES_UNAVAILABLE', 'Exchange rates are unavailable right now. Try again.', 503);

  it('keeps the error and its Retry when only the spelling of the amount changes', async () => {
    let failing = true;
    const { convert } = setup({
      convert: (request) => (failing ? Promise.reject(down()) : Promise.resolve(answer(request))),
    });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await screen.findByRole('alert');
    expect(convert).toHaveBeenCalledTimes(1);

    await userEvent.type(amountField(), ' ');
    await quiet();
    expect(screen.getByRole('alert')).toHaveTextContent('Exchange rates are unavailable');
    expect(convert).toHaveBeenCalledTimes(1);

    failing = false;
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    expect(await screen.findByText('233.56 EUR')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(convert).toHaveBeenCalledTimes(2);
  });

  it('Retry works again and again until the service answers', async () => {
    let failures = 3;
    const { convert } = setup({
      convert: (request) =>
        failures-- > 0 ? Promise.reject(down()) : Promise.resolve(answer(request)),
    });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    for (let attempt = 2; attempt <= 3; attempt++) {
      await screen.findByRole('alert');
      await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
      await waitFor(() => {
        expect(convert).toHaveBeenCalledTimes(attempt);
      });
    }
    await screen.findByRole('alert'); // the third call failed too
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    expect(await screen.findByText('233.56 EUR')).toBeInTheDocument();
    expect(convert).toHaveBeenCalledTimes(4);
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('recovers by itself when the request really changes after an error', async () => {
    let failing = true;
    const { convert } = setup({
      convert: (request) => (failing ? Promise.reject(down()) : Promise.resolve(answer(request))),
    });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await screen.findByRole('alert');
    failing = false;
    await userEvent.selectOptions(toSelect(), 'GBP');
    await waitFor(() => {
      expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    });
    expect(convert).toHaveBeenCalledTimes(2);
    expect(panel()).toHaveTextContent('250 USD =');
  });

  it('the stale notice keeps its Retry when the spelling of the amount changes', async () => {
    let stale = true;
    const { convert } = setup({
      convert: (request) => Promise.resolve(answer(request, { stale })),
    });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await screen.findByText(/Live rates are unavailable right now/);
    await userEvent.type(amountField(), ' ');
    await quiet();
    expect(screen.getByText(/Live rates are unavailable right now/)).toBeInTheDocument();
    expect(convert).toHaveBeenCalledTimes(1);

    stale = false;
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    await waitFor(() => {
      expect(screen.queryByText(/Live rates are unavailable right now/)).not.toBeInTheDocument();
    });
    expect(convert).toHaveBeenCalledTimes(2);
  });
});

describe('Currency mode: stale, error and recovery', () => {
  it('says plainly that the rates are saved ones, with both dates, and offers Retry', async () => {
    let stale = true;
    setup({
      convert: (request) =>
        Promise.resolve(
          stale
            ? answer(request, { stale: true, fetchedAt: '2026-12-15T08:00:00Z' })
            : answer(request),
        ),
    });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    const notice = await screen.findByText(/Live rates are unavailable right now/);
    expect(notice).toHaveTextContent('published 2026-12-16');
    expect(notice).toHaveTextContent('last retrieved 2026-12-15 08:00 UTC');
    expect(screen.getByText('233.56 EUR')).toBeInTheDocument(); // the saved result is still shown
    expect(screen.getByRole('status')).toHaveTextContent('saved rates');

    stale = false;
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    await waitFor(() => {
      expect(screen.queryByText(/Live rates are unavailable right now/)).not.toBeInTheDocument();
    });
    expect(panel()).toHaveTextContent('Last retrieved 2026-12-17 09:14 UTC');
  });

  it('shows an error with Retry when no rates exist, and recovers', async () => {
    let down = true;
    setup({
      convert: (request) =>
        down
          ? Promise.reject(
              new ApiError(
                'RATES_UNAVAILABLE',
                'Exchange rates are unavailable right now. Try again.',
                503,
              ),
            )
          : Promise.resolve(answer(request)),
    });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Exchange rates are unavailable right now. Try again.',
    );
    expect(panel()).not.toHaveTextContent('233.56');

    down = false;
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    expect(await screen.findByText('233.56 EUR')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('shows a distinct message when the service cannot be reached', async () => {
    setup({
      convert: () =>
        Promise.reject(new ApiError('NETWORK_ERROR', 'Cannot reach the calculator service', 0)),
    });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Cannot reach the calculator service');
    expect(alert).not.toHaveTextContent('NETWORK_ERROR');
  });

  it('shows a friendly message for an unexpected failure', async () => {
    setup({ convert: () => Promise.reject(new Error('boom')) });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    expect(await screen.findByRole('alert')).toHaveTextContent('Something went wrong. Try again.');
  });

  it('retries by itself when the browser comes back online after a network failure', async () => {
    let offline = true;
    const { convert } = setup({
      convert: (request) =>
        offline
          ? Promise.reject(new ApiError('NETWORK_ERROR', 'Cannot reach the calculator service', 0))
          : Promise.resolve(answer(request)),
    });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await screen.findByRole('alert');
    offline = false;
    act(() => {
      window.dispatchEvent(new Event('online'));
    });
    expect(await screen.findByText('233.56 EUR')).toBeInTheDocument();
    expect(convert).toHaveBeenCalledTimes(2);
  });

  it('does not retry on the online event after an error the network did not cause', async () => {
    const { convert } = setup({
      convert: () =>
        Promise.reject(
          new ApiError('UNSUPPORTED_CURRENCY', 'XYZ is not a supported currency', 422),
        ),
    });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await screen.findByRole('alert');
    act(() => {
      window.dispatchEvent(new Event('online'));
    });
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(convert).toHaveBeenCalledTimes(1);
  });

  it('shows an error and disables the form when the currency list fails, and recovers on Retry', async () => {
    let down = true;
    const { currencies } = setup({
      currencies: () =>
        down
          ? Promise.reject(
              new ApiError(
                'RATES_UNAVAILABLE',
                'Exchange rates are unavailable right now. Try again.',
                503,
              ),
            )
          : Promise.resolve(LIST),
    });
    expect(await screen.findByRole('alert')).toHaveTextContent('Exchange rates are unavailable');
    expect(fromSelect()).toBeDisabled();
    expect(toSelect()).toBeDisabled();
    expect(amountField()).toBeDisabled();
    // It says what happened, not that it is still loading.
    expect(panel()).toHaveTextContent('Currencies could not be loaded');
    expect(within(fromSelect()).getByRole('option')).toHaveTextContent('Currencies unavailable');
    expect(screen.queryByText('Loading currencies')).not.toBeInTheDocument();

    down = false;
    await userEvent.click(screen.getByRole('button', { name: 'Retry loading currencies' }));
    await listLoaded();
    expect(currencies).toHaveBeenCalledTimes(2);
    expect(amountField()).toBeEnabled();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
});

describe('Currency mode: remembering the pair', () => {
  it('restores a remembered pair and remembers a new one', async () => {
    window.localStorage.setItem(PAIR_KEY, JSON.stringify({ from: 'GBP', to: 'JPY' }));
    setup();
    await listLoaded();
    expect(fromSelect()).toHaveValue('GBP');
    expect(toSelect()).toHaveValue('JPY');

    await userEvent.selectOptions(toSelect(), 'EUR');
    expect(JSON.parse(window.localStorage.getItem(PAIR_KEY) ?? 'null')).toEqual({
      from: 'GBP',
      to: 'EUR',
    });
  });

  it('falls back to USD to EUR when the remembered pair is unusable', async () => {
    window.localStorage.setItem(PAIR_KEY, JSON.stringify({ from: 'XXX', to: 'JPY' }));
    setup();
    await listLoaded();
    expect(fromSelect()).toHaveValue('USD');
    expect(toSelect()).toHaveValue('EUR');
  });

  it('works when storage is unavailable', async () => {
    const getItem = vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('blocked');
    });
    const setItem = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('blocked');
    });
    setup();
    await listLoaded();
    expect(fromSelect()).toHaveValue('USD');
    await userEvent.selectOptions(toSelect(), 'GBP');
    expect(toSelect()).toHaveValue('GBP');
    getItem.mockRestore();
    setItem.mockRestore();
  });
});

describe('Currency mode: inactive and hidden', () => {
  it('makes no request until it is active', async () => {
    const { currencies, convert, setActive } = setup({ active: false });
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(currencies).not.toHaveBeenCalled();
    expect(convert).not.toHaveBeenCalled();

    setActive(true);
    await listLoaded();
    expect(currencies).toHaveBeenCalledTimes(1);
  });

  it('does not send a pending debounced amount once it has been hidden', async () => {
    const { convert, setActive } = setup();
    await listLoaded();
    await userEvent.type(amountField(), '250');
    setActive(false); // hidden before the debounce fires
    await new Promise((resolve) => setTimeout(resolve, 450));
    expect(convert).not.toHaveBeenCalled();
    expect(amountField()).toHaveValue('250'); // its state is kept
  });

  it('does not retry on the online event while hidden', async () => {
    const { convert, setActive } = setup({
      convert: () =>
        Promise.reject(new ApiError('NETWORK_ERROR', 'Cannot reach the calculator service', 0)),
    });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await screen.findByRole('alert');
    setActive(false);
    act(() => {
      window.dispatchEvent(new Event('online'));
    });
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(convert).toHaveBeenCalledTimes(1);
  });

  it('does not fetch again merely because the tab is shown again', async () => {
    const { convert, currencies, setActive } = setup();
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await screen.findByText('233.56 EUR');
    setActive(false);
    setActive(true);
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(convert).toHaveBeenCalledTimes(1);
    expect(currencies).toHaveBeenCalledTimes(1);
    expect(screen.getByText('233.56 EUR')).toBeInTheDocument();
  });

  it('resends an unanswered request when it is shown again', async () => {
    const first = deferred<ConvertResponse>();
    let calls = 0;
    const { convert, setActive } = setup({
      convert: (request) => (++calls === 1 ? first.promise : Promise.resolve(answer(request))),
    });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await waitFor(() => {
      expect(convert).toHaveBeenCalledTimes(1);
    });
    setActive(false); // the in-flight request is abandoned
    setActive(true);
    expect(await screen.findByText('233.56 EUR')).toBeInTheDocument();
    expect(convert).toHaveBeenCalledTimes(2);
  });

  it('does not touch services it does not use', async () => {
    // fakeServices provides only `currency`; any other feature would throw if used.
    setup();
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    expect(await screen.findByText('233.56 EUR')).toBeInTheDocument();
  });
});

describe('Currency mode: keyboard and accessibility', () => {
  it('is usable by keyboard alone, in a logical order', async () => {
    const { convert } = setup();
    await listLoaded();
    await userEvent.tab();
    expect(amountField()).toHaveFocus();
    await userEvent.keyboard('250');
    await userEvent.tab();
    expect(fromSelect()).toHaveFocus();
    await userEvent.tab();
    expect(screen.getByRole('button', { name: 'Swap currencies' })).toHaveFocus();
    await userEvent.tab();
    expect(toSelect()).toHaveFocus();
    await userEvent.tab({ shift: true });
    await userEvent.tab({ shift: true });
    await userEvent.tab({ shift: true });
    expect(amountField()).toHaveFocus();
    await userEvent.keyboard('{Enter}'); // Enter always converts now, even if the debounce already did
    expect(await screen.findByText('233.56 EUR')).toBeInTheDocument();
    expect(convert).toHaveBeenCalled();
    expect(convert.mock.calls.every(([request]) => request.amount === '250')).toBe(true);
  });

  it('activates Swap and Retry with Space and Enter', async () => {
    setup({ convert: () => Promise.reject(new ApiError('RATES_UNAVAILABLE', 'down', 503)) });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await screen.findByRole('alert');
    const swap = screen.getByRole('button', { name: 'Swap currencies' });
    swap.focus();
    await userEvent.keyboard(' ');
    expect(fromSelect()).toHaveValue('EUR');
    await userEvent.keyboard('{Enter}');
    expect(fromSelect()).toHaveValue('USD');
  });

  it.each([
    ['loading the list', async () => {}],
    [
      'ready',
      async () => {
        await listLoaded();
        await userEvent.type(amountField(), '250{Enter}');
        await screen.findByText('233.56 EUR');
      },
    ],
    [
      'an invalid amount',
      async () => {
        await listLoaded();
        await userEvent.type(amountField(), 'abc');
        await screen.findByRole('alert');
      },
    ],
  ])('has no axe violations while %s', async (_name, arrange) => {
    const { container } = setup();
    await arrange();
    await expectNoAxeViolations(container);
  });

  it('has no axe violations with a stale notice or an error', async () => {
    const { container } = setup({
      convert: (request) => Promise.resolve(answer(request, { stale: true })),
    });
    await listLoaded();
    await userEvent.type(amountField(), '250{Enter}');
    await screen.findByText(/Live rates are unavailable right now/);
    await expectNoAxeViolations(container);
  });

  it('has no axe violations when the list fails', async () => {
    const { container } = setup({
      currencies: () =>
        Promise.reject(
          new ApiError(
            'RATES_UNAVAILABLE',
            'Exchange rates are unavailable right now. Try again.',
            503,
          ),
        ),
    });
    await screen.findByRole('alert');
    await expectNoAxeViolations(container);
  });

  it('wraps a very long result instead of hiding digits', async () => {
    setup({
      convert: (request) =>
        Promise.resolve(answer(request, { result: '19708260000000000000.00', to: 'EUR' })),
    });
    await listLoaded();
    await userEvent.type(amountField(), '999999999999999{Enter}');
    const result = await screen.findByText('19,708,260,000,000,000,000.00 EUR');
    expect(result).toHaveAttribute('data-size', 'longer');
  });
});

describe('Currency mode against the shared contract fixtures', () => {
  const convertFixture = forState(loadFixture('convert'), 'fresh');
  const listFixture = forState(loadFixture('currencies'), 'fresh');
  const codes = new Set(
    (listFixture.cases[0]?.response as CurrenciesResponse).currencies.map((c) => c.code),
  );
  const cases = convertFixture.cases.filter((c) => {
    const request = c.request as ConvertRequest;
    return (
      c.status === 200 &&
      typeof request.amount === 'string' &&
      request.amount === (c.response as ConvertResponse).amount && // typed text equals the echo
      codes.has(request.from) &&
      codes.has(request.to)
    );
  });

  it('has cases to drive', () => {
    expect(cases.length).toBeGreaterThanOrEqual(10);
  });

  it.each(cases.map((c) => [c.name, c] as const))('%s', async (_name, testCase) => {
    const convertFetch = contractFetch(convertFixture).fetch;
    const listFetch = contractFetch(listFixture).fetch;
    const urlOf = (input: RequestInfo | URL) =>
      typeof input === 'string' ? input : input instanceof URL ? input.href : input.url;
    const router = ((input: RequestInfo | URL, init?: RequestInit) =>
      (urlOf(input).endsWith('/currencies') ? listFetch : convertFetch)(
        input,
        init,
      )) as typeof fetch;
    const api = createCurrencyApi(createHttpClient({ fetch: router }));
    renderWithServices(<CurrencyMode active />, fakeServices({ currency: api }));
    await listLoaded();

    const request = testCase.request as ConvertRequest;
    const expected = testCase.response as ConvertResponse;
    await userEvent.selectOptions(fromSelect(), request.from);
    await userEvent.selectOptions(toSelect(), request.to);
    await userEvent.click(amountField());
    await userEvent.paste(request.amount);
    await userEvent.keyboard('{Enter}');

    const lines = await within(panel()).findByText(/ = /, undefined, { timeout: 2000 });
    expect(lines).toBeInTheDocument();
    await waitFor(() => {
      expect(panel()).toHaveTextContent(
        `${expected.result.replace(/\B(?=(\d{3})+(?!\d))/g, ',')} ${expected.to}`,
      );
    });
    expect(panel()).toHaveTextContent(`published ${expected.rateDate}`);
    expect(panel()).toHaveTextContent('1 ' + expected.from + ' = ');
  });
});

afterEach(() => {
  vi.restoreAllMocks();
});
